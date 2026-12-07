"""小型 JSONC 语法树，保留未改动节点与注释的原始字节；拒绝重复键。"""
import json
import re
from secure import Refused


class Node:
    def __init__(self, start, end, value, children=None):
        self.start, self.end, self.value = start, end, value
        self.children = children


class Document:
    def __init__(self, text):
        self.text, self.i = text, 0
        self.root = self.node()
        self.skip()
        if self.i != len(text) or not isinstance(self.root.value, dict):
            raise Refused('configuration_jsonc')

    def skip(self):
        while self.i < len(self.text):
            m = re.match(r'\s+|//[^\n]*(?:\n|$)|/\*[\s\S]*?\*/', self.text[self.i:])
            if not m:
                break
            self.i += m.end()

    def node(self):
        self.skip()
        a = self.i
        if a >= len(self.text):
            raise Refused('configuration_jsonc')
        ch = self.text[a]
        if ch not in '{[':
            try:
                val, n = json.JSONDecoder().raw_decode(self.text[a:])
            except ValueError:
                raise Refused('configuration_jsonc') from None
            self.i += n
            return Node(a, self.i, val)
        obj = ch == '{'
        end = '}' if obj else ']'
        children = {} if obj else []
        val = {} if obj else []
        self.i += 1
        self.skip()
        while self.i < len(self.text) and self.text[self.i] != end:
            if obj:
                k = self.node().value
                self.skip()
                if not isinstance(k, str) or k in children or self.text[self.i:self.i+1] != ':':
                    raise Refused('configuration_jsonc')
                self.i += 1
                n = self.node()
                children[k], val[k] = n, n.value
            else:
                n = self.node()
                children.append(n)
                val.append(n.value)
            self.skip()
            if self.text[self.i:self.i+1] != ',':
                break
            self.i += 1
            self.skip()
        if self.text[self.i:self.i+1] != end:
            raise Refused('configuration_jsonc')
        self.i += 1
        return Node(a, self.i, val, children)

    def set(self, keys, value):
        n = self.root
        for i, k in enumerate(keys):
            if not isinstance(n.value, dict):
                raise Refused('configuration_shape')
            if k not in n.children:
                v = value
                for suffix in reversed(keys[i+1:]):
                    v = {suffix: v}
                insert = json.dumps(k) + ': ' + json.dumps(v, ensure_ascii=False)
                pos = n.end - 1
                # 有 trailing comma 时不能再加一个逗号。
                prefix = ''
                if n.children:
                    last = list(n.children.values())[-1]
                    tail = self.text[last.end:pos]
                    prefix = '' if ',' in re.sub(r'//[^\n]*|/\*[\s\S]*?\*/', '', tail) else ','
                return self.text[:pos] + prefix + '\n' + insert + '\n' + self.text[pos:]
            n = n.children[k]
        return self.text[:n.start] + json.dumps(value, ensure_ascii=False) + self.text[n.end:]

    def append(self, keys, value):
        n = self.root
        for k in keys:
            if not isinstance(n.value, dict):
                raise Refused('configuration_shape')
            if k not in n.children:
                return self.set(keys, [value])
            n = n.children[k]
        if not isinstance(n.value, list):
            raise Refused('configuration_shape')
        pos = n.end - 1
        tail = self.text[n.children[-1].end:pos] if n.children else ''
        tail = re.sub(r'//[^\n]*|/\*[\s\S]*?\*/', '', tail)
        comma = ',' if n.children and ',' not in tail else ''
        return self.text[:pos] + comma + '\n' + json.dumps(value, ensure_ascii=False) + '\n' + self.text[pos:]

    def remove(self, keys, value):
        n = self.root
        for k in keys:
            if not isinstance(n.value, dict) or k not in n.children:
                raise Refused('owned_node_changed')
            n = n.children[k]
        if not isinstance(n.value, list) or n.value.count(value) != 1:
            raise Refused('owned_node_changed')
        i = n.value.index(value)
        item = n.children[i]
        a, b = item.start, item.end
        # 只移除 owned item 与一个分隔逗号，不碰其它节点/注释。
        j = b
        saved = self.i
        self.i = j
        self.skip()
        j = self.i
        self.i = saved
        if self.text[j:j+1] == ',':
            return self.text[:a] + self.text[b:j] + self.text[j+1:]
        if i:
            prev = n.children[i-1]
            gap = self.text[prev.end:a]
            saved = self.i
            self.i = prev.end
            self.skip()
            comma = self.i
            self.i = saved
            if self.text[comma:comma+1] == ',':
                return self.text[:comma] + self.text[comma+1:a] + self.text[b:]
        return self.text[:a] + self.text[b:]

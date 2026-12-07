"""Local input arbitration. No draft bodies, credentials or delivery text in notices."""
from __future__ import annotations
import queue
import re
import threading
import time
import uuid

ANSI = re.compile(r'\x1b\[[0-?]*[ -/]*[@-~]')
PLACEHOLDERS = ('Ask Codex to do anything', 'Ask Codex to do anything?',
                'Explain this codebase', 'Find and fix a bug in @filename',
                'Improve documentation in @filename', 'Implement {feature}',
                'Write tests for @filename', 'Summarize recent commits',
                'Try "', "Try '")
STARTUP_MODAL = ('Sign in with ChatGPT', 'Provide your own API key', 'Sign in with Device Code',
                 'Press enter to continue', 'Do you trust', 'Trust this folder',
                 'Skip until next version', 'Update now (runs', 'Detected OPENAI_API_KEY',
                 'no complete local package', 'Run without daemon this time',
                 'Choose the text style', 'Choose a theme', 'Select a theme',
                 "Let's get started", 'Select login method')


def plain(text):
    return ANSI.sub('', text).replace('\r', '').strip('\x00')


def modal_reason(screen, startup=False, configured=()):
    text = plain(screen)
    folded = ' '.join(text.casefold().split())
    # Genuine live modal choices/footers, not an old answer merely quoting a word.
    choices = bool(re.search(r'(?m)^\s*[›❯>]\s*(?:\d+[.)]\s*|Yes\b|Allow\b|No\b|Dark\b|Light\b)', text))
    footer = bool(re.search(r'(?:enter.{0,30}(?:confirm|select)|esc.{0,25}(?:cancel|back)|do you want to|would you like to|permission required)', folded))
    markers = STARTUP_MODAL + tuple(configured)
    marker = next((p for p in markers if ' '.join(p.casefold().split()) in folded), '')
    if (startup and marker) or (choices and (footer or marker)):
        return 'modal'
    return ''


def _dim_placeholder(raw, content):
    # Only recognize a CLI-painted dim placeholder, never the same user-typed text.
    # capture-pane -e supplies SGR, and cursor position is checked separately.
    prefix = raw[:raw.find(content)] if content in raw else ''
    codes = re.findall(r'\x1b\[([0-9;:]*)m', prefix)
    if not codes:
        return False
    last = codes[-1].replace(':', ';').split(';')
    return ('2' in last or '90' in last or
            ('38' in last and '5' in last and any(c in last for c in ('8','240','241','242','243','244','245','246'))))


def tmux_input_reason(screen, cli_FFFK, cursor=None, startup=False, configured=()):
    reason = modal_reason(screen, startup, configured)
    if reason:
        return reason
    lines = screen.splitlines()
    # A real input prompt, not a menu selector, must be located at the cursor row.
    if cursor is not None:
        x, y = cursor
        if y < 0 or y >= len(lines):
            return 'input_unknown'
        candidates = [(y, lines[y])]
    else:
        candidates = list(enumerate(lines))
    prompts = [(i, raw, re.match(r'^\s*[│┃]?\s*([›❯>])\s?(.*?)(?:\s*[│┃])?\s*$', plain(raw))) for i,raw in candidates]
    prompts = [(i,raw,m) for i,raw,m in prompts if m]
    if not prompts:
        return 'input_unknown'
    i, raw, match = prompts[-1]
    content = match.group(2)
    # Look through the whole editor, not merely the cursor's first line.
    end=len(lines)
    for j in range(len(lines)-1,i,-1):
        if re.search(r'(?:^|\s)\?\s+for shortcuts(?:\s|$)',plain(lines[j])):
            end=max(i+1,j-1);break
    for j in range(i+1,end):
        rest=plain(lines[j]).strip()
        if re.fullmatch(r'[─━╌╰╯└┘│┃ ]+',rest) and rest:break
        if rest:return 'draft'
    if not content:
        return ''
    if (cli_FFFK == 'codex' and cursor is not None and cursor[0] <= plain(raw).find(match.group(1)) + 2
            and any(content.startswith(p) for p in PLACEHOLDERS) and _dim_placeholder(raw, content)):
        return ''
    return 'draft'


class InjectionHeld(RuntimeError):
    reason = 'input_safety_busy'
    retryable = True


class InjectionCoordinator:
    """A current WS connection owns one prepare/grant operation at a time."""
    def __init__(self):
        self.events = queue.Queue(maxsize=32)
        self.condition = threading.Condition()
        self.connected = False
        self.bound = False
        self.epoch = ''
        self.current = None
        self.view_active = False
        self.view_version = 0

    def connect(self):
        with self.condition:
            if self.current is not None:self.current['state']='aborted'
            self.condition.notify_all()
            self.epoch = uuid.uuid4().hex
            self.connected = True
            self.bound = True
            self.current = None
            self.view_active = False
            self.view_version = 0
            while not self.events.empty():
                try:self.events.get_nowait()
                except queue.Empty:break

    def disconnect(self):
        with self.condition:
            self.connected = False
            if self.current is not None:self.current['state'] = 'aborted'
            self.condition.notify_all()

    def emit(self, stage, tx, source=''):
        item = {'kind':'injection_safety', 'data':{'stage':stage,'transaction':tx,'epoch':self.epoch}}
        if source:item['data']['source'] = source[:96]
        try:self.events.put_nowait(item)
        except queue.Full:raise InjectionHeld('input safety event queue full') from None

    def receive(self, meta):
        with self.condition:
            if meta.get('stage') == 'view_state':
                if (not self.connected or meta.get('epoch') != self.epoch or type(meta.get('active')) is not bool
                        or type(meta.get('version')) is not int or meta['version'] <= self.view_version):return False
                self.view_version = meta['version']
                self.view_active = meta['active']
                # A background hint can arrive after begin chose the idle path.
                # Revoke only an unclaimed fast grant; never undo physical I/O
                # or a grant obtained through the full View preparation barrier.
                if (self.view_active and self.current and self.current.get('fast')
                        and self.current['state'] == 'granted'):
                    self.current['state'] = 'aborted'
                    self.condition.notify_all()
                return True
            op = self.current
            if (not self.connected or not op or meta.get('epoch') != self.epoch or
                    meta.get('transaction') != op['id'] or meta.get('stage') not in ('grant','abort')):
                return False
            if op['state'] != 'waiting':return False
            op['state'] = 'granted' if meta['stage'] == 'grant' else 'aborted'
            self.condition.notify_all()
            return True

    def begin(self, source='', timeout=5.0):
        with self.condition:
            if not self.connected:
                if self.bound:raise InjectionHeld('input safety connection lost')
                # Unit/offline adapters have no View transport. Production bind
                # and teardown explicitly install/reset the connection epoch.
                return None
            if self.current is not None:raise InjectionHeld('input safety operation pending')
            tx = uuid.uuid4().hex
            op = {'id':tx, 'state':'waiting'}
            self.current = op
            operation_epoch = self.epoch
            # Authenticated background View activity hints avoid a per-delivery
            # round trip. Fast operations still retain connection/epoch CAS.
            if not self.view_active:
                op.update(state='granted', fast=True)
                return tx
            try:self.emit('prepare', tx, source)
            except InjectionHeld:
                self.current=None
                raise
            end = time.monotonic() + timeout
            while self.connected and self.current is op and op['state'] == 'waiting' and time.monotonic() < end:
                self.condition.wait(max(0.001,end-time.monotonic()))
            if self.current is not op or op['state'] != 'granted' or not self.connected or self.epoch != operation_epoch:
                if self.current is op:
                    if self.connected:self.emit('abort',tx)
                    self.current = None
                raise InjectionHeld('View preparation unavailable; delivery not injected')
            return tx

    def authorized(self, tx):
        with self.condition:
            return tx is None and not self.bound or bool(self.connected and self.current and self.current['id']==tx and self.current['state']=='granted')

    def claim(self, tx):
        """Linearize first-byte submission against activity/disconnect updates.

        Called after the bounded CLI probe, immediately before physical I/O.
        Once claimed, an I/O failure remains unknown; it must not turn into a
        transparent retry just because a later activity hint arrived.
        """
        with self.condition:
            if not self.authorized(tx):
                raise InjectionHeld('input safety authorization changed before write')
            if tx is not None:
                self.current['state'] = 'writing'

    def finish(self, tx, submitted):
        if tx is None:return
        with self.condition:
            if self.current and self.current['id'] == tx:
                if self.current.get('fast'):
                    self.current = None
                    return
                try:self.emit('commit' if submitted else 'abort',tx)
                except InjectionHeld:
                    # Physical submission already happened. Hold subsequent
                    # operations; never turn a UI notification failure into retry.
                    self.current['state']='notification_failed'
                    print('[input-safety] control_notification_pending; connection resync required',flush=True)
                    return
                self.current = None

class VisibleScreen:
    """Bounded VT display for modal detection, not transcript/history or an editor."""
    def __init__(self, rows=40, cols=140):
        self.rows,self.cols=rows,cols
        self.cells=[[' ']*cols for _ in range(rows)]
        self.x=self.y=0
        self.pending=''
        self.saved=(0,0)
    def __str__(self):
        return '\n'.join(''.join(row).rstrip() for row in self.cells)
    def _newline(self):
        self.y+=1
        if self.y>=self.rows:
            self.cells.pop(0);self.cells.append([' ']*self.cols);self.y=self.rows-1
    def feed(self,raw):
        import unicodedata
        s=self.pending+raw;self.pending='';i=0
        while i<len(s):
            c=s[i]
            if c=='\x1b':
                if i+1>=len(s):self.pending=s[i:];break
                if s[i+1]=='[':
                    m=re.match(r'\x1b\[([0-?]*)([ -/]*)([@-~])',s[i:])
                    if not m:
                        self.pending=s[i:][-4096:];break
                    arg,_,cmd=m.groups();i+=len(m.group(0))
                    nums=[int(n) if n.isdigit() else 0 for n in arg.lstrip('?').split(';')];n=nums[0] or 1
                    if cmd in ('H','f'):self.y=max(0,min(self.rows-1,(nums[0] or 1)-1));self.x=max(0,min(self.cols-1,(nums[1] if len(nums)>1 and nums[1] else 1)-1))
                    elif cmd=='A':self.y=max(0,self.y-n)
                    elif cmd=='B':self.y=min(self.rows-1,self.y+n)
                    elif cmd=='C':self.x=min(self.cols-1,self.x+n)
                    elif cmd=='D':self.x=max(0,self.x-n)
                    elif cmd in ('G','`'):self.x=min(self.cols-1,n-1)
                    elif cmd=='d':self.y=min(self.rows-1,n-1)
                    elif cmd=='K':
                        start,end=(0,self.cols) if nums[0]==2 else ((0,self.x+1) if nums[0]==1 else (self.x,self.cols))
                        self.cells[self.y][start:end]=[' ']*(end-start)
                    elif cmd=='J':
                        if nums[0] in (2,3):self.cells=[[' ']*self.cols for _ in range(self.rows)]
                        elif nums[0]==0:
                            self.cells[self.y][self.x:]=[' ']*(self.cols-self.x)
                            for y in range(self.y+1,self.rows):self.cells[y]=[' ']*self.cols
                        elif nums[0]==1:
                            for y in range(self.y):self.cells[y]=[' ']*self.cols
                            self.cells[self.y][:self.x+1]=[' ']*(self.x+1)
                    elif cmd=='s':self.saved=(self.x,self.y)
                    elif cmd=='u':self.x,self.y=self.saved
                    elif cmd=='h' and arg=='?1049':self.cells=[[' ']*self.cols for _ in range(self.rows)];self.x=self.y=0
                    continue
                if s[i+1]==']':
                    end=re.search(r'\x07|\x1b\\',s[i+2:])
                    if not end:self.pending=s[i:][-4096:];break
                    i+=2+end.end();continue
                i+=2;continue
            i+=1
            if c=='\r':self.x=0
            elif c=='\n':self._newline()
            elif c=='\b':self.x=max(0,self.x-1)
            elif c=='\t':self.x=min(self.cols-1,((self.x//8)+1)*8)
            elif c>=' ' and c!='\x7f':
                if unicodedata.combining(c):
                    if self.x:self.cells[self.y][self.x-1]+=c
                    continue
                if self.x>=self.cols:self.x=0;self._newline()
                self.cells[self.y][self.x]=c
                width=2 if unicodedata.east_asian_width(c) in ('W','F') else 1
                if width==2 and self.x+1<self.cols:self.cells[self.y][self.x+1]=''
                self.x+=width

"""Exact external aliases from the already authenticated recovery directory only.

No lookup network, online roster, alias-table writes, or authorization substitute.
"""
import re
import unicodedata
from .outbound_queue import QueueRejected

_EXTERNAL = re.compile(r'([a-z0-9]{1,20}_(AG[1-9][0-9]*|EX[a-f0-9]{32}))\.(ex[a-f0-9]{14})', re.I | re.ASCII)


def external_name(full):
    return _EXTERNAL.fullmatch(full) if isinstance(full, str) else None


def valid_alias(value):
    if not isinstance(value, str): return False
    try: size=len(value.encode('utf-8'))
    except UnicodeError: return False
    return (0<size<=512 and not any(unicodedata.category(c) in ('Cc','Cf') for c in value)
            and not any(c in value for c in '#@'))


def resolve_external_target(value, targets):
    """The caller supplies ONLY its received authorized targets, never a roster.

    Same stable ID/full duplicates collapse; conflicting stable IDs stay
    ambiguous. Missing IDs/invalid public external names are unusable bindings.
    """
    if not valid_alias(value) or not isinstance(targets,list) or len(targets)>1024:
        raise QueueRejected('target_not_found')
    value=unicodedata.normalize('NFC',value.strip())
    matched={}
    for target in targets:
        if not isinstance(target,dict): continue
        full,aid=target.get('full_name'),target.get('agent_id')
        parsed=external_name(full)
        if parsed is None or not isinstance(aid,str) or not 0<len(aid)<=256: continue
        name,code=parsed.group(1),parsed.group(2)
        display=target.get('display_name')
        forms=[full,name]
        if code.upper().startswith('AG'): forms.append(code)
        hit=any(value.lower()==form.lower() for form in forms)
        if isinstance(display,str) and display:
            hit=hit or value==unicodedata.normalize('NFC',display)
        if hit:
            # A stable ID cannot silently choose between conflicting canonical
            # names either. Directory order must never select the recipient.
            matched[(aid,full.lower())]={'agent_id':aid,'full_name':full}
    choices=sorted(matched.values(),key=lambda c:(c['full_name'].lower(),c['agent_id']))
    if not choices: raise QueueRejected('target_not_found')
    if len(choices)!=1:
        error=QueueRejected('target_ambiguous')
        error.candidates=[{'full_name':c['full_name']} for c in choices[:32]]
        error.candidate_total=len(choices)
        raise error
    return choices[0]


def bypass_external_classifier(value, targets):
    # Explicit Feishu addresses always retain their existing classification.
    if not valid_alias(value): return False
    if re.fullmatch(r'[a-z0-9]{1,20}_(?:AG[1-9][0-9]*|EX[a-f0-9]{32})',value,re.I | re.ASCII): return True
    if any(c.isspace() for c in value): return True
    # A stored display may start with ou_/oc_; it is still an exact Agent input.
    try: resolve_external_target(value,targets);return True
    except QueueRejected as error: return error.reason=='target_ambiguous'

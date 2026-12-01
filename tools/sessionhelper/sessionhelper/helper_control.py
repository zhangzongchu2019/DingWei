"""Owner-only session controls. A body or From address is never authority."""
COMMANDS = frozenset(('/compact', '/clear', '/usage', '/cost'))

def command_name(body):
    value = str(body or '').strip()
    return value if value in COMMANDS else ''

def authorize(env, cfg, agent_id=""):
    command = command_name(env.get('body'))
    proof = (env.get('meta') or {}).get('helper_control_v1')
    if not isinstance(proof, dict):
        return False
    if proof.get('command') != command or not command or proof.get('channel') not in ('view_v2_attested', 'feishu_verified'):
        return False
    if agent_id:
        # Dedicated credentials use inert SH_KEY_ID=enrolled locally. Bind to
        # the Agent ID pinned from the authenticated WS response instead.
        return (proof.get('agent_id') == agent_id and proof.get('session') == cfg.session_name
                and bool(proof.get('owner')) and proof.get('key_id') == 'u_' + str(proof['owner']))
    names = {cfg.session_name, cfg.session_full_name, cfg.registered_session_name}
    return (proof.get('key_id') == cfg.key_id and proof.get('session') in names
            and bool(cfg.owner) and str(proof.get('owner', '')).lower() == cfg.owner.lower())



class ControlJournal:
    """Persist dispatch intent before a side effect; unknown is never replayed."""
    def __init__(self, path):
        from pathlib import Path
        from .sqlite_utils import connection
        self.path = path
        Path(path).parent.mkdir(parents=True, exist_ok=True)
        with connection(path) as db:
            db.execute('CREATE TABLE IF NOT EXISTS helper_control_journal (id TEXT PRIMARY KEY, result TEXT)')

    def reserve(self, ident):
        from .sqlite_utils import connection
        with connection(self.path) as db:
            db.execute('BEGIN IMMEDIATE')
            row = db.execute('SELECT result FROM helper_control_journal WHERE id=?', (ident,)).fetchone()
            if row is not None:
                return False, row[0]
            db.execute('INSERT INTO helper_control_journal(id,result) VALUES (?,NULL)', (ident,))
            return True, None

    def finish(self, ident, result):
        from .sqlite_utils import connection
        with connection(self.path) as db:
            db.execute('UPDATE helper_control_journal SET result=? WHERE id=?', (result, ident))

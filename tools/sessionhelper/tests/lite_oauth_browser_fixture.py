"""Test-only stdin controller, driving the production flow against a numeric-loopback fake."""
import json
from pathlib import Path
import sys
import tempfile
from _lite_oauth_fixture import Provider
from sessionhelper.lite_identity import IdentityOwner
from sessionhelper.lite_oauth import OAuthFlow

def emit(value):print(json.dumps(value),flush=True)

with tempfile.TemporaryDirectory(prefix='lb-',dir='/tmp')as directory,Provider()as provider,IdentityOwner(provider.config(Path(directory)))as owner,OAuthFlow(owner)as flow:
    emit({'url':flow.begin()})
    for line in sys.stdin:
        command=json.loads(line)['command']
        if command=='finish':
            try:flow.finish();emit({'finished':True})
            except ValueError:emit({'finished':False})
        elif command=='status':emit({'exchanges':len(provider.exchanges),'identity_exists':(owner.config.state_dir/'token.json').is_file()})
        elif command=='stop':break

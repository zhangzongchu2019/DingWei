"""External profile owner entry point; L04 will wire persistent communications."""
import argparse
import json
from pathlib import Path
import sys
import time
import webbrowser
from .lite_config import LiteConfig, LiteError
from .lite_identity import IdentityOwner
from .lite_oauth import OAuthFlow
from .lite_ipc import LocalBroker


def main(argv=None):
    parser=argparse.ArgumentParser(description='lite L02身份/本地IPC；CLI尚待L04规则屏障')
    parser.add_argument('--issuer',default='https://dw123.cmjrt.com')
    parser.add_argument('--local-test-provider',action='store_true',help='仅numeric loopback HTTP假提供者')
    action=parser.add_mutually_exclusive_group(required=True)
    action.add_argument('--login',action='store_true')
    action.add_argument('--run',action='store_true')
    action.add_argument('--status',action='store_true')
    action.add_argument('--mcp-config',action='store_true')
    args=parser.parse_args(argv)
    try:
        config=LiteConfig(args.issuer,Path.home(),args.local_test_provider)
        with IdentityOwner(config)as owner:
            if args.login:
                with OAuthFlow(owner)as flow:
                    url=flow.begin()
                    # URL contains challenge/state, never verifier or bearer.
                    if not webbrowser.open_new_tab(url):
                        raise LiteError('browser_open_failed')
                    print(json.dumps(flow.finish(),sort_keys=True))
                return 0
            owner.load()
            if args.status:
                print(json.dumps(owner.public_status(),sort_keys=True));return 0
            if args.mcp_config:
                print(json.dumps(owner.mcp_config(sys.executable),sort_keys=True));return 0
            with LocalBroker(owner):
                print(json.dumps(owner.public_status(),sort_keys=True),flush=True)
                while True:time.sleep(0.2)
    except KeyboardInterrupt:
        return 130
    except (LiteError,OSError,ValueError):
        print('LITE_PROFILE_REJECTED',file=sys.stderr)
        return 1

#!/bin/bash
ROOT=/home/is3/dw-r731-integration
cd "$ROOT" || exit 1
FAIL=0
chk() {
  local file="$1" lit="$2"
  if grep -qF "$lit" "$file"; then echo "PIN_OK $file :: $lit"; else echo "PIN_MISSING $file :: $lit"; FAIL=1; fi
}
chk VERSION '0.3.0.1'
chk internal/version/version.go 'const Version = "0.3.0.1"'
chk internal/version/helper_0233_test.go 'const bundledHelperVersion = "0.3.0.1"'
chk internal/version/helper_0233_test.go 'const release = "0.3.0.1"'
chk internal/version/version_test.go 'const lastReleased = "0.3.0.0"'
chk tests/pilot-project-context/local_context_roundtrip.py "root_release_version=='0.3.0.1'"
chk tests/pilot-project-context/local_context_roundtrip.py "bundled_helper_version='0.3.0.1'"
chk tools/sessionhelper/sessionhelper/__init__.py '__version__ = "0.3.0.1"'
chk tools/sessionhelper/tests/test_sessionhelper.py 'bundled_helper_version = "0.3.0.1"'
chk tools/sessionhelper/tests/test_sessionhelper.py 'read_text().strip(), "0.3.0.1"'
chk tools/sessionhelper/tests/test_setup.py 'BUNDLED_HELPER_VERSION = "0.3.0.1"'
echo '=== 0.3.0.0 literal in product (non-test) code — page-source check ==='
grep -rn --include='*.go' --include='*.js' -F '0.3.0.0' cmd/ internal/ view-service/ 2>/dev/null | grep -v '_test.go' || echo '(none)'
echo '=== residual 0.3.0.0 outside docs/archive/evidence (classify each) ==='
grep -rn --include='*.go' --include='*.py' --include='*.js' --include='*.sh' --include='VERSION' -F '0.3.0.0' . 2>/dev/null | grep -v -E '^\./(docs/|openspec/changes/archive/|node_modules/|\.git/)' || echo '(none)'
echo "VERSION_CHECK_FAIL=$FAIL"

// Test-only browser routing: keep renderer-cli-view-regression.js byte-identical.
const { chromium, webkit } = require('playwright');
chromium.launch = options => webkit.launch({
  ...options,
  executablePath: '/tmp/k31-wk-libs/webkit-wrapper.sh',
});

// Keep the baseline's built-in channel=chrome default from selecting a different
// browser. No page, fixture, clock, or assertion changes; both use the exact
// default Chromium runtime used by the full runner (headless, --no-sandbox).
const {chromium}=require('playwright');
const launch=chromium.launch.bind(chromium);
chromium.launch=async function(options={}) {
  const actual={...options}; const requested=actual.channel||null; delete actual.channel;
  const browser=await launch(actual);
  console.error('PAIRED_BROWSER '+JSON.stringify({requested_channel:requested,actual_channel:'default chromium',version:browser.version(),headless:actual.headless,args:actual.args}));
  return browser;
};

const fs = require('fs');
const http = require('http');
const path = require('path');

class EnvironmentUnavailable extends Error {}

function regressionCollector() {
  const failures = [];
  let passed = 0;
  return {
    get total() { return passed + failures.length; },
    async check(name, fn) {
      try {
        await fn();
        passed++;
        console.log(`  PASS ${name}`);
      } catch (err) {
        failures.push(`${name}: ${err.message}`);
        console.log(`  FAIL ${name}: ${err.message}`);
      }
    },
    finish() {
      if (failures.length) throw new Error(`${failures.length} regression check(s) failed\n${failures.join('\n')}`);
    },
  };
}

function chromiumForRegression() {
  try {
    return require('playwright').chromium;
  } catch (err) {
    throw new EnvironmentUnavailable(`Playwright unavailable: ${err.message}`);
  }
}

async function launchChromium() {
  const chromium = chromiumForRegression();
  try {
    const options = { headless: true };
    if (process.env.PW_CHANNEL) options.channel = process.env.PW_CHANNEL;
    return await chromium.launch(options);
  } catch (err) {
    if (/executable doesn't exist|browser.*not found|failed to launch/i.test(err.message || '')) {
      throw new EnvironmentUnavailable(`Chromium unavailable: ${err.message}`);
    }
    throw err;
  }
}

async function startRendererServer(rendererOverride = null) {
  const rendererPath = path.join(__dirname, 'renderer-canary-sse.html');
  let renderer;
  try {
    renderer = rendererOverride === null ? fs.readFileSync(rendererPath) : Buffer.from(rendererOverride);
  } catch (err) {
    throw new EnvironmentUnavailable(`renderer fixture unavailable: ${err.message}`);
  }
  const server = http.createServer((req, res) => {
    const pathname = new URL(req.url, 'http://renderer.test').pathname;
    if (pathname !== '/renderer-canary-sse.html') {
      res.writeHead(404, { 'Content-Type': 'text/plain' });
      res.end('not found');
      return;
    }
    res.writeHead(200, { 'Content-Type': 'text/html; charset=utf-8', 'Cache-Control': 'no-store' });
    res.end(renderer);
  });
  const sockets = new Set();
  server.on('connection', socket => {
    sockets.add(socket);
    socket.once('close', () => sockets.delete(socket));
  });
  await new Promise((resolve, reject) => {
    server.once('error', reject);
    server.listen(0, '127.0.0.1', resolve);
  }).catch(err => { throw new EnvironmentUnavailable(`fixture server unavailable: ${err.message}`); });
  const port = server.address().port;
  return {
    url: `http://127.0.0.1:${port}/renderer-canary-sse.html`,
    close: () => new Promise(resolve => {
      server.close(resolve);
      for (const socket of sockets) socket.destroy();
    }),
  };
}

function finishRegression(err) {
  if (err instanceof EnvironmentUnavailable) {
    console.error(`ENVIRONMENT_UNAVAILABLE: ${err.message}`);
    process.exitCode = 3;
    return;
  }
  console.error(err && (err.stack || err.message) || err);
  process.exitCode = 2;
}

// Shared mobile entry actions; every existing business assertion stays in its suite.
async function revealMobileTools(page) {
  const menu=page.locator('#mobileTools');
  if(await menu.count() && await menu.isVisible() && !await menu.evaluate(n=>n.open))await page.locator('#mobileTools > summary').click();
}
async function scrollToHistoryTop(page) {
  await page.waitForFunction(()=>!historyBootstrapPending&&!historyLoading&&historyHasOlder&&
    (timeline.scrollHeight>timeline.clientHeight+1||!historyObserver||historyNearTop||!timeline.firstElementChild),null,{timeout:10000});
  const t=page.locator('#timeline');
  await t.evaluate(n=>{n.style.scrollBehavior='auto';});
  const box=await t.boundingBox();
  await page.mouse.move(box.x+box.width-2,box.y+box.height/2);
  await page.mouse.wheel(0,-await t.evaluate(n=>Math.max(200,n.scrollHeight)));
}

module.exports = { revealMobileTools, scrollToHistoryTop, finishRegression, launchChromium, regressionCollector, startRendererServer };

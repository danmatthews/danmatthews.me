import puppeteer from 'puppeteer';
let input = '';
for await (const chunk of process.stdin) input += chunk;
const browser = await puppeteer.launch({headless: true, executablePath: process.env.PUPPETEER_EXECUTABLE_PATH || undefined, args: ['--no-sandbox']});
try {
    const page = await browser.newPage();
    await page.setViewport({width: 1200, height: 630, deviceScaleFactor: 1});
    const images = [];
    for (const {html, id} of JSON.parse(input)) {
        await page.setContent(html, {waitUntil: 'load'});
        await page.evaluate(() => document.fonts.ready);
        images.push({id, png: await page.screenshot({type: 'png', encoding: 'base64'})});
    }
    process.stdout.write(JSON.stringify(images));
} finally { await browser.close(); }

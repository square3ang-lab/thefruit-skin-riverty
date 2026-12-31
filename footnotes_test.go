package skin

import (
	"os/exec"
	"testing"
)

// Set NODE_PATH to the directory containing playwright-core for browser tests.
func TestNamedFootnotePreview(t *testing.T) {
	if exec.Command("node", "-e", `require.resolve('playwright-core')`).Run() != nil {
		t.Skip("requires Node and playwright-core")
	}
	out, err := exec.Command("node", "-e", `
const { chromium } = require('playwright-core');
const assert = require('node:assert/strict');
(async () => {
  const browser = await chromium.launch();
  try {
    const page = await browser.newPage({ viewport: {width: 320, height: 480} });
    page.setDefaultTimeout(3000);
    await page.setContent('<article class="wiki-article">' +
      '<sup id="fnref-1"><a href="#fn-1">[별]</a></sup>' +
      '<sup style="float:right"><a href="#fn-1">[별]</a></sup>' +
      '<sup><a href="#fn-2">[2]</a></sup>' +
      '<ol class="wiki-footnotes"><li id="fn-1"><span id="fn-별">[별]</span> ' +
      '<a href="#source">출처</a> <a href="#fnref-1">↩</a></li></ol></article>');
    const ref = page.locator('sup a').nth(1);
    await ref.click();
    assert.equal(await page.evaluate(() => location.hash), '#fn-1');
    await page.locator('a[href="#fnref-1"]').click();
    await page.addStyleTag({path:'assets/riverty.css'});
    await page.addStyleTag({path:'assets/footnotes.css'});
    await page.addScriptTag({path:'assets/footnotes.js'});
    await ref.hover();
    const note = page.locator('.footnote-preview:popover-open');
    const box = await note.boundingBox();
    assert(box.x >= 0 && box.y >= 0 && box.x + box.width <= 320 && box.y + box.height <= 480);
    assert.equal(await page.locator('[id="fn-별"]').count(), 1);
    assert.equal(await note.locator('[href="#fnref-1"]').count(), 0);
    await ref.click();
    assert.equal(await page.evaluate(() => location.hash), '#fnref-1');
    await page.keyboard.press('Tab');
    assert(await note.locator('a[href="#source"]:focus').count());
    await page.keyboard.press('Escape');
    assert(await ref.evaluate(a => a === document.activeElement));
    assert.equal(await note.count(), 0);
    await page.locator('a[href="#fn-2"]').click();
    assert.equal(await page.evaluate(() => location.hash), '#fn-2');
  } finally {
    await browser.close();
  }
})();
`).CombinedOutput()
	if err != nil {
		t.Fatalf("%v: %s", err, out)
	}
}

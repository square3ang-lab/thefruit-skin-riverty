package skin

import (
	"os/exec"
	"testing"
)

func TestArticleLinkContrast(t *testing.T) {
	if exec.Command("node", "-e", `require.resolve('playwright-core')`).Run() != nil {
		t.Skip("requires Node and playwright-core")
	}
	out, err := exec.Command("node", "-e", `
const { chromium } = require('playwright-core');
const assert = require('node:assert/strict');
(async () => {
  const browser = await chromium.launch();
  try {
    const page = await browser.newPage();
    await page.setContent('<article class="wiki-article">' +
      '<div style="background:linear-gradient(90deg,#bbbbff,#00bbff)">' +
      '<div style="background:light-dark(#ffffff80,#00000080);color:light-dark(black,white)">' +
      '<span><a href="#">코리아볼 스튜디오</a></span></div></div>' +
      '<table><tr><td style="background-color:light-dark(#ffbbbb,#995050);color:light-dark(black,white)">' +
      '<a href="#">멤버</a><a href="#"><span style="color:orange">지정 색상</span></a></td></tr></table></article>');
    await page.addStyleTag({ path: 'assets/riverty.css' });
    for (const colorScheme of ['light','dark']) {
      await page.emulateMedia({colorScheme});
      const colors = await page.locator('a').evaluateAll(links => {
        const ctx = document.createElement('canvas').getContext('2d');
        return links.map(a => {
          ctx.fillStyle = getComputedStyle(a.firstElementChild || a).color;
          ctx.fillRect(0,0,1,1);
          return Array.from(ctx.getImageData(0,0,1,1).data).slice(0,3);
        });
      });
      assert.deepEqual(colors[2], [255,165,0]);
      const backgrounds = colorScheme === 'dark' ? [[60,93,127],[153,80,80]] : [[188,221,255],[255,187,187]];
      const luminance = rgb => rgb.reduce((sum,c,i) => {
        c /= 255;
        return sum + [.2126,.7152,.0722][i] * (c <= .04045 ? c / 12.92 : ((c+.055)/1.055)**2.4);
      }, .05);
      backgrounds.forEach((bg,i) => {
        assert(colors[i][2] - colors[i][0] >= 60, 'link needs a distinct blue tint');
        const ratio = luminance(bg)/luminance(colors[i]);
        assert(Math.max(ratio,1/ratio) >= 4.5, 'low link contrast in '+colorScheme);
      });
    }
  } finally { await browser.close() }
})().catch(error => { console.error(error); process.exitCode = 1; });
`).CombinedOutput()
	if err != nil {
		t.Fatalf("%v: %s", err, out)
	}
}

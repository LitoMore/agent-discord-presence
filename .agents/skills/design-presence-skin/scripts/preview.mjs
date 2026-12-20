// Run the desktop's real fixture renderer without installing a pack or starting Presence.
import {spawnSync} from 'node:child_process';
import {copyFileSync, existsSync, lstatSync, mkdirSync, mkdtempSync, rmSync, writeFileSync} from 'node:fs';
import {tmpdir} from 'node:os';
import {basename, join, resolve} from 'node:path';

const [skin] = process.argv.slice(2);
if (!skin || process.argv.length !== 3) {
  console.error('Usage: node preview.mjs "Pocket pager" | path/to/skin.json');
  process.exit(1);
}

const desktop = resolve(import.meta.dirname, '../../../../apps/desktop');
const work = mkdtempSync(join(tmpdir(), 'presence-preview-'));
try {
  // Expose just this manifest and its siblings to the normal skin loader.
  const pack = skin.endsWith('.json');
  let marks = '';
  if (pack) {
    const icons = skin.slice(0, -5) + '.agents';
    if (existsSync(icons) && lstatSync(icons).isDirectory()) marks = resolve(icons);
    const dir = join(work, 'skins');
    mkdirSync(dir);
    for (const suffix of ['.json', '.png', '.webp', '.app.png', '.menu.png']) {
      const file = skin.slice(0, -5) + suffix;
      if (suffix !== '.json' && !existsSync(file)) continue;
      const info = lstatSync(file);
      if (!info.isFile() || info.size > 4 * 1024 * 1024) throw new Error(`Invalid skin file: ${file}`);
      copyFileSync(file, join(dir, basename(file)));
    }
  }

  // Add the preview test only to this invocation. Leave the source tree untouched.
  const overlay = join(work, 'overlay.json');
  const target = join(desktop, 'presence_skill_preview_test.go');
  writeFileSync(overlay, JSON.stringify({Replace: {[target]: join(import.meta.dirname, 'preview_test.go')}}));
  const output = mkdtempSync(join(tmpdir(), 'presence-skin-'));
  const result = spawnSync('go', ['test', '-overlay', overlay, '-count=1', '-run', '^TestPresenceSkinPreview$', '.'], {
    cwd: desktop,
    stdio: 'inherit',
    env: {...process.env, ADP_UI_SNAPSHOTS: output, ADP_PREVIEW_SKIN: pack ? '' : skin, ADP_PREVIEW_ROOT: work, ADP_PREVIEW_MARKS: marks},
  });
  if (result.error) throw result.error;
  if (result.status !== 0 || !existsSync(join(output, 'en-overview.png'))) {
    rmSync(output, {recursive: true, force: true});
    process.exitCode = 1;
  } else {
    console.log(output);
  }
} finally {
  rmSync(work, {recursive: true, force: true});
}

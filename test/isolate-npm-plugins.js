import {mkdtempSync, rmSync} from 'node:fs';
import {tmpdir} from 'node:os';
import {join} from 'node:path';

// Keep local integrations and global npm packages out of test fixtures.
process.env.ADP_NPM_AUTOLOAD = '0';
const directory = mkdtempSync(join(tmpdir(), 'adp-test-config-'));
process.env.ADP_CONFIG = join(directory, 'config.json');
process.once('exit', () => rmSync(directory, {recursive: true, force: true}));

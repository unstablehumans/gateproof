import { execFileSync } from 'node:child_process';
import { resolve } from 'node:path';
import { defineConfig } from '@playwright/test';

const address = '127.0.0.1:4181';
const baseURL = 'http://' + address;
const go = resolve(execFileSync('go', ['env', 'GOROOT'], { encoding: 'utf8' }).trim(), 'bin/go');
const policy = {
  address, go, assets: resolve('../../web/dist'),
  repositories: [{ url: 'https://example.invalid/fixture.git' }],
  commands: [{ program: 'go', path: go, arguments: ['vet', './...'] }],
};

export default defineConfig({
  testDir: './integration',
  outputDir: './test-results/package',
  use: { baseURL, screenshot: 'only-on-failure' },
  webServer: {
    command: 'go build -o ../../bin/gpweb-check ../../cmd/gpweb && printf "%s" "$POLICY" | env -i ../../bin/gpweb-check',
    env: { POLICY: JSON.stringify(policy) },
    url: baseURL,
    reuseExistingServer: false,
    timeout: 120_000,
  },
});

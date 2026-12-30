/*
 * Copyright IBM Corp. All Rights Reserved.
 *
 * SPDX-License-Identifier: Apache-2.0
 */

import { system, filesystem } from "gluegun";

const src = filesystem.path(__dirname, "..");
// eslint-disable-next-line @typescript-eslint/no-var-requires
const { version } = require("../package.json");

// Each run starts the CLI from the TypeScript sources through ts-node, which takes a few seconds
jest.setTimeout(60000);

const cli = async (cmd: string) =>
  system.run("node " + filesystem.path(src, "bin", "fabric-cli") + ` ${cmd}`);

test("outputs version", async () => {
  const output = await cli("--version");
  expect(output).toContain(version);
});

// '-h' rather than '--help': '--help' is caught by the argv parser (yargs, via nconf) that
// fabric-common sets up when loaded, which prints only its own options and exits
test("outputs help", async () => {
  const output = await cli("-h");
  expect(output).toContain(`fabric-cli/${version}`);
  expect(output).toContain("interop");
});

test("outputs help for an unknown command", async () => {
  const output = await cli("no-such-command");
  expect(output).toContain(`fabric-cli/${version}`);
  expect(output).toContain("COMMANDS");
});

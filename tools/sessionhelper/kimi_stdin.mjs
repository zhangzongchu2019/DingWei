// Keep user prompts out of the operating system's process argument list.
import { realpath } from 'node:fs/promises';
import { pathToFileURL } from 'node:url';

const binary = process.env.SH_KIMI_BIN;
if (!binary) throw new Error('SH_KIMI_BIN is required');
const resumeArgs = process.argv.slice(2);
let prompt = '';
for await (const chunk of process.stdin) prompt += chunk;
if (!prompt) throw new Error('empty prompt');
const entry = await realpath(binary);
process.argv = [process.execPath, entry, '-p', prompt, '--output-format', 'stream-json', ...resumeArgs];
await import(pathToFileURL(entry).href);

import {copyFile, mkdir} from "node:fs/promises";
import {dirname, resolve} from "node:path";
import {fileURLToPath} from "node:url";

const root = resolve(dirname(fileURLToPath(import.meta.url)), "..");
const target = resolve(root, "dist/assets/vendor");

await mkdir(target, {recursive: true});
await Promise.all([
    copyFile(resolve(root, "node_modules/markdown-it/dist/markdown-it.min.js"), resolve(target, "markdown-it.min.js")),
    copyFile(resolve(root, "node_modules/markdown-it/LICENSE"), resolve(target, "markdown-it.LICENSE.txt")),
]);

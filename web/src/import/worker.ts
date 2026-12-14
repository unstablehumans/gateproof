import { readReport } from "./reader";

self.onmessage = async ({ data }: MessageEvent<File>) => {
  self.postMessage(await readReport(data));
};

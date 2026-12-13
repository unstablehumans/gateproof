const limit = 1024 * 1024;

export function problem(text: string) {
  if (text.length > limit || new TextEncoder().encode(text).length > limit)
    return "configSize";
  if (!text.trim()) return "configBlank";
}

export async function readDocument(file: File, signal: AbortSignal) {
  if (file.size > limit) return { error: "configImportSize" } as const;
  const bytes = await new Promise<ArrayBuffer>((resolve, reject) => {
    const reader = new FileReader();
    const cancel = () => reader.abort();
    reader.onload = () => resolve(reader.result as ArrayBuffer);
    reader.onerror = reader.onabort = () =>
      reject(new Error("File unavailable"));
    reader.onloadend = () => signal.removeEventListener("abort", cancel);
    signal.addEventListener("abort", cancel, { once: true });
    reader.readAsArrayBuffer(file);
  });
  signal.throwIfAborted();
  try {
    // Preserve the BOM and original line endings until the first actual edit.
    return {
      yaml: new TextDecoder("utf-8", { fatal: true, ignoreBOM: true }).decode(
        bytes,
      ),
    };
  } catch {
    return { error: "configEncoding" } as const;
  }
}

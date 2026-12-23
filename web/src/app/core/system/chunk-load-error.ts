const CHUNK_ERROR_NAME = 'ChunkLoadError';
// Angular's `RuntimeError` code for a `@defer` block whose dependencies failed to load. A production build keeps only
// the code in the text ("NG0750"): the failed import is not in it, so the code is the only sign.
const DEFER_LOADING_FAILED_CODE = -750;
const MAX_CAUSE_DEPTH = 8;

// Chrome and Edge, Safari and WebKit, Firefox: what each engine says when `import()` cannot load a module.
// WebKit says "Importing a module script failed" for a missing file, and a MIME type error for a file answered with index.html.
// Only these phrases count. Other module errors do not match and reach the default handler.
const CHUNK_ERROR_MESSAGES = [
  'failed to fetch dynamically imported module',
  'importing a module script failed',
  'is not a valid javascript mime type for module script',
  'error loading dynamically imported module',
];

/** Whether `err`, or an error in its `cause` chain, is a failed load of a lazy module. */
export function isChunkLoadError(err: unknown): boolean {
  let current: unknown = err;
  for (let depth = 0; depth < MAX_CAUSE_DEPTH && current != null; depth++) {
    if (matchesChunkError(current)) {
      return true;
    }
    current = typeof current === 'object' ? (current as { cause?: unknown }).cause : undefined;
  }
  return false;
}

function matchesChunkError(err: unknown): boolean {
  if (typeof err === 'string') {
    return hasChunkMessage(err);
  }
  if (typeof err !== 'object') {
    return false;
  }
  const { name, message, code } = err as { name?: unknown; message?: unknown; code?: unknown };
  return (
    name === CHUNK_ERROR_NAME ||
    code === DEFER_LOADING_FAILED_CODE ||
    (typeof message === 'string' && hasChunkMessage(message))
  );
}

function hasChunkMessage(text: string): boolean {
  const lower = text.toLowerCase();
  return CHUNK_ERROR_MESSAGES.some((known) => lower.includes(known));
}

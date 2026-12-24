/**
 * The draft of a point panel after a save that worked, field by field: one still as it was `sent` takes what the server
 * kept (a trimmed name, a trap's state), and one typed since the send stays as typed, so it still counts as unsaved.
 */
export function takeSaved<T extends object>(draft: T, sent: T, kept: T): T {
  const next = { ...kept };
  for (const key of Object.keys(draft) as (keyof T)[]) {
    if (JSON.stringify(draft[key]) !== JSON.stringify(sent[key])) {
      next[key] = draft[key];
    }
  }
  return next;
}

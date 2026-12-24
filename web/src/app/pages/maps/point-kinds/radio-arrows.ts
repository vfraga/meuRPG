/** Arrow keys inside a radio list or a segmented choice (the radio pattern): the next one takes the focus and the choice. */
export function radioArrows(event: KeyboardEvent): void {
  const keys = ['ArrowUp', 'ArrowDown', 'ArrowLeft', 'ArrowRight'];
  if (!keys.includes(event.key)) {
    return;
  }
  event.preventDefault();
  const step = event.key === 'ArrowUp' || event.key === 'ArrowLeft' ? -1 : 1;
  const buttons = Array.from(
    (event.currentTarget as HTMLElement).querySelectorAll<HTMLElement>('[role="radio"]'),
  );
  const here = buttons.findIndex((b) => b === document.activeElement);
  const next = buttons[(Math.max(0, here) + step + buttons.length) % buttons.length];
  next?.focus();
  next?.click();
}

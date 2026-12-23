import { expect, type Page } from '@playwright/test';

// Layout checks that axe does not make (docs/design/README.md#how-a-screen-is-made).
// They catch what a screenshot review missed in PR #56: a search field's
// words over its magnifier, radio tiles with their words stuck to the top,
// and button icons a pixel or two below their words. Each check measures the
// page; none compares pictures, so a new screen needs no reference image.
//
// 1. An icon with words in the same row (a button, a tag, a notice): the
//    icon's middle lines up with the middle of the capitals, within 1px
//    (with the first line, in a row aligned to the top). A button's or a
//    chip's content sits in the middle of it, within 2px.
// 2. No text runs over an icon by more than 2px. An open list lies over its field: what is in the list is compared with
//    the list's own words, never with the words under it.
// 3. A radio or checkbox drawn as a tile (it has a border): its words keep
//    at least 6px from the tile's top and bottom edges. Centred or
//    aligned to the top are both fine (the design decides); words stuck to
//    an edge are not.
// 4. Inside a card (`.mr-panel`), no button or link sits outside the card's
//    box: a row whose columns do not shrink pushed "⋮" and "Revelar aos
//    jogadores" out of the initiative card beside the session's side panels.
// 5. A form field's floating label keeps at least 4px (capitals to baseline)
//    from the words just above it: the outline of the field pushes the label
//    up over its own box, so a heading placed right over the field touched it
//    ("Dano a mais" over "Dados", #577). The approved board leaves about
//    13px; under 4px the two read as touching.
// 6. An attunement chip on a gear row stays on the line of the other members of its marks group (the marks and the
//    bonus chip): the group drops under the name as a whole and may hold only the chip; a chip alone on a line while
//    the rest of its group stays on another is a finding.
// 7. The heading of a section with a count beside it ("Sintonização" and "Sintonizados: 2 de 3") shares a baseline with
//    it, within 1px.
// 8. A row marked `data-one-line` is one line, or two lines when the second line holds only what is marked
//    `data-wrap-group` (the marks and the chips), at the name's x: none of its words wraps and every box in it shares
//    the first box's line. A name marked `data-chip-ref` is never under 96px unless its whole text is narrower, and the
//    row's words end before the button's column starts.
// 9. A box marked `data-whole` shows each thing it holds whole or not at all: an item that is drawn (its top is inside the
//    box) does not reach past the box's left or right edge ("duas mãos" cut to "duas mã", an icon cut in half).
// 10. A group marked `data-equal-width="<selector>"` has every visible element matching the selector the same width, within
//    1px (the buttons of one list, the pair at the foot of a sheet).
// 11. A chip marked `data-chip` sits on the middle of the capitals of the words marked `data-chip-ref` in its row
//    (`data-chip-row`), within 2px; a chip on the second line, under the name, has no capitals to line up with.
// 12. A name marked `data-chip-ref` in a `data-one-line` row does not end in an ellipsis while its own line has room:
//    the space between two items of the name's line, or after the last one, is at most 4px beyond the box's own gap.
// 13. A line marked `data-chip-legend` wraps by whole items: each item (a chip and its words) is one line tall, and none
//    reaches past the legend's box, so a word never drops away from its chip and no item is cut.
//
// None of these asks for things to be centred in general: a button's own
// line is centred because a button is a fixed-height control, and an icon
// lines up with its own words. Everything else follows the approved design.

export interface LayoutIssue {
  kind: 'icon-text' | 'one-line' | 'unequal-width' | 'chip-baseline' | 'chip-alone' | 'head-baseline' | 'off-centre' | 'overlap' | 'tile' | 'outside-card' | 'label-touch' | 'cut' | 'name-cut-with-room' | 'legend-broken';
  where: string;
  detail: string;
}

/** Runs in the page (it is serialized, so it uses nothing from outside). */
function auditLayout(): LayoutIssue[] {
  const issues: LayoutIssue[] = [];
  const ctx = document.createElement('canvas').getContext('2d')!;

  const visible = (el: Element): boolean => {
    const r = el.getBoundingClientRect();
    // 1px or less: a visually hidden label (clipped), for screen readers.
    if (r.width <= 1 || r.height <= 1) return false;
    // The content of a closed <details> is not shown (its summary is).
    const closed = el.closest('details:not([open])');
    if (closed && !el.closest('summary')) return false;
    const cs = getComputedStyle(el);
    return cs.visibility !== 'hidden' && cs.display !== 'none' && Number(cs.opacity) !== 0;
  };
  const describeEl = (el: Element): string => {
    const name = (el.getAttribute('aria-label') || el.textContent || '').replace(/\s+/g, ' ').trim();
    return `<${el.tagName.toLowerCase()}> "${name.slice(0, 50)}"`;
  };
  // The text a person reads in an element: not the icons' ligature names
  // ("arrow_back") nor the visually hidden words for screen readers.
  const textNodesOf = (el: Element): Text[] => {
    const out: Text[] = [];
    const walker = document.createTreeWalker(el, NodeFilter.SHOW_TEXT);
    for (let n = walker.nextNode(); n; n = walker.nextNode()) {
      const p = n.parentElement;
      if (!p || !n.textContent?.trim()) continue;
      if (p.closest('mat-icon, .mat-icon, .mr-visually-hidden, .cdk-visually-hidden')) continue;
      if (!visible(p)) continue;
      out.push(n as Text);
    }
    return out;
  };
  // Where a text's capitals are on screen: from the baseline up to the
  // height of an "H" in its font. Icons line up with that band.
  const capitals = (node: Text) => {
    const range = document.createRange();
    range.selectNodeContents(node);
    const rects = [...range.getClientRects()].filter((r) => r.width > 0 && r.height > 0);
    if (rects.length === 0) return null;
    const cs = getComputedStyle(node.parentElement!);
    ctx.font = `${cs.fontStyle} ${cs.fontWeight} ${cs.fontSize} ${cs.fontFamily}`;
    const h = ctx.measureText('H');
    const baseline = rects[0].top + h.fontBoundingBoxAscent;
    return {
      top: baseline - h.actualBoundingBoxAscent,
      bottom: baseline,
      lines: new Set(rects.map((r) => Math.round(r.top))).size,
    };
  };

  // Every check below is one inner function per element, called in the order of the header comment, except the floating
  // label (5), which runs last. It returns the findings of that element; `collect` runs it on every element a selector
  // matches and keeps them in order.
  const collect = (selector: string, check: (el: Element) => LayoutIssue[]): void => {
    for (const el of document.querySelectorAll(selector)) issues.push(...check(el));
  };
  type Caps = NonNullable<ReturnType<typeof capitals>>;
  const textsOf = (el: Element): Caps[] =>
    textNodesOf(el)
      .map(capitals)
      .filter((t) => t !== null);
  const isOneLine = (texts: Caps[]): boolean => texts.every((t) => t.lines === 1) && new Set(texts.map((t) => Math.round(t.top))).size === 1;
  const firstOf = (texts: Caps[]): Caps => texts.reduce((a, b) => (b.top < a.top ? b : a));
  const rectsOf = (n: Text): DOMRect[] => {
    const range = document.createRange();
    range.selectNodeContents(n);
    return [...range.getClientRects()];
  };

  // 1a. Every icon with words in the same row: the icon's middle lines up
  //     with the middle of the capitals. In a row centred on its cross axis
  //     (a button, a tag, "Salvo."), only when the words fit on one line; in
  //     a row aligned to the top (a notice), with the first line.
  // A badge pinned to a corner (position: absolute) is placed on purpose.
  const inFlow = (el: Element) => !['absolute', 'fixed'].includes(getComputedStyle(el).position);
  // The row of an icon that is checked in 1a and 1a': in flow, not in a field's prefix or suffix, in a row that is not a column.
  const flexRowOf = (icon: Element): Element | null => {
    if (!visible(icon) || !inFlow(icon) || !inFlow(icon.parentElement!)) return null;
    if (icon.closest('.mat-mdc-form-field-icon-prefix, .mat-mdc-form-field-icon-suffix')) return null;
    const row = icon.parentElement;
    if (!row) return null;
    const cs = getComputedStyle(row);
    if (!cs.display.includes('flex') || cs.flexDirection.startsWith('column')) return null;
    return row;
  };
  const iconMiddle = (icon: Element): LayoutIssue[] => {
    const row = flexRowOf(icon);
    if (!row) return [];
    const cs = getComputedStyle(row);
    const align = getComputedStyle(icon).alignSelf === 'auto' ? cs.alignItems : getComputedStyle(icon).alignSelf;
    const texts = textsOf(row);
    if (texts.length === 0) return [];
    const topAligned = align === 'flex-start' || align === 'start';
    if (!topAligned && (!isOneLine(texts) || align !== 'center')) return [];
    const first = firstOf(texts);
    const r = icon.getBoundingClientRect();
    const d = r.top + r.height / 2 - (first.top + first.bottom) / 2;
    if (Math.abs(d) <= 1) return [];
    return [
      {
        kind: 'icon-text',
        where: describeEl(row),
        detail: `the icon's middle is ${Math.abs(d).toFixed(1)}px ${d > 0 ? 'below' : 'above'} the middle of the capitals`,
      },
    ];
  };

  // 1a'. An icon and its words share a line: in a row that is not a column, the words' first line starts beside the
  //      icon, not under it (a wrapping row whose text cannot shrink leaves the icon alone on a line of its own).
  const iconBesideWords = (icon: Element): LayoutIssue[] => {
    const row = flexRowOf(icon);
    if (!row) return [];
    const texts = textsOf(row);
    if (texts.length === 0) return [];
    const first = firstOf(texts);
    const r = icon.getBoundingClientRect();
    if (first.top <= r.bottom - 1) return [];
    return [
      {
        kind: 'icon-text',
        where: describeEl(row),
        detail: 'the icon has a line of its own: the words start under it, not beside it',
      },
    ];
  };

  // 1b. A control's content (icon and one line of words) sits in the middle
  //     of the control.
  const controlCentre = (c: Element): LayoutIssue[] => {
    if (!visible(c)) return [];
    const box = c.getBoundingClientRect();
    if (box.height > 72) return [];
    const icons = [...c.querySelectorAll('mat-icon, .mat-icon')].filter(
      (i) => visible(i) && inFlow(i) && inFlow(i.parentElement!),
    );
    const texts = textsOf(c);
    if (texts.length === 0 || !isOneLine(texts)) return [];
    const tops = [texts[0].top, ...icons.map((i) => i.getBoundingClientRect().top)];
    const bottoms = [texts[0].bottom, ...icons.map((i) => i.getBoundingClientRect().bottom)];
    const d = (Math.min(...tops) + Math.max(...bottoms)) / 2 - (box.top + box.height / 2);
    if (Math.abs(d) <= 2) return [];
    return [
      {
        kind: 'off-centre',
        where: describeEl(c),
        detail: `the content is ${Math.abs(d).toFixed(1)}px ${d > 0 ? 'below' : 'above'} the middle`,
      },
    ];
  };

  // 2. Text over an icon.
  // Words clipped by an ancestor (an ellipsized name) are not drawn past its edge.
  const clipOf = (n: Text, scope: Element): DOMRect | null => {
    for (let a = n.parentElement; a && a !== scope.parentElement; a = a.parentElement) {
      if (getComputedStyle(a).overflowX !== 'visible') return a.getBoundingClientRect();
    }
    return null;
  };
  const overIcon = (n: Text, scope: Element, icon: Element, ir: DOMRect): LayoutIssue[] => {
    const clip = clipOf(n, scope);
    const out: LayoutIssue[] = [];
    for (const r of rectsOf(n)) {
      const left = clip ? Math.max(r.left, clip.left) : r.left;
      const right = clip ? Math.min(r.right, clip.right) : r.right;
      const x = Math.min(right, ir.right) - Math.max(left, ir.left);
      const y = Math.min(r.bottom, ir.bottom) - Math.max(r.top, ir.top);
      if (x > 2 && y > 2) {
        out.push({
          kind: 'overlap',
          where: describeEl(scope),
          detail: `"${n.textContent!.trim().slice(0, 30)}" runs ${x.toFixed(0)}px over the icon "${icon.textContent!.trim()}"`,
        });
      }
    }
    return out;
  };
  const textOverIcon = (icon: Element): LayoutIssue[] => {
    if (!visible(icon)) return [];
    const ir = icon.getBoundingClientRect();
    const scope = icon.closest('mat-form-field, button, label, li') ?? icon.parentElement;
    if (!scope) return [];
    // A select draws its open list inside its own field, as a layer over it: the two do not share a surface.
    const list = icon.closest('[role="listbox"]');
    return textNodesOf(scope)
      .filter((n) => n.parentElement!.closest('[role="listbox"]') === list)
      .flatMap((n) => overIcon(n, scope, icon, ir));
  };

  // 3. Radio and checkbox tiles: the words keep clear of the edges. Measured
  //    on the words' lines (the radio's 40px touch area may reach closer, by
  //    design). PR #56 had them 2px from the top and 25px from the bottom.
  const tileEdges = (tile: Element): LayoutIssue[] => {
    if (!visible(tile) || parseFloat(getComputedStyle(tile).borderTopWidth) === 0) return [];
    const lines = textNodesOf(tile).flatMap((n) => rectsOf(n).filter((r) => r.height > 0));
    if (lines.length === 0) return [];
    const t = tile.getBoundingClientRect();
    const top = Math.min(...lines.map((r) => r.top)) - t.top;
    const bottom = t.bottom - Math.max(...lines.map((r) => r.bottom));
    if (top >= 6 && bottom >= 6) return [];
    return [
      {
        kind: 'tile',
        where: describeEl(tile),
        detail: `the words are ${top.toFixed(0)}px from the top edge and ${bottom.toFixed(0)}px from the bottom one (at least 6px each)`,
      },
    ];
  };

  // 4. Controls stay inside their card. A card that scrolls on purpose is
  //    left out, and so is a control that is not on screen.
  const inScrollStrip = (c: Element): boolean => {
    // A strip that scrolls sideways on purpose (the tabs of a narrow card) clips its own controls.
    // The same goes for the kinds list of the table's content (a nav with a list), which scrolls inside its card.
    const strip = c.closest('[role="tablist"], .menu__list');
    return !!strip && ['auto', 'scroll'].includes(getComputedStyle(strip).overflowX);
  };
  const controlOutside = (c: Element, card: Element, cb: DOMRect): LayoutIssue[] => {
    if (!visible(c) || !inFlow(c) || c.closest('.cdk-visually-hidden, .mr-visually-hidden')) return [];
    if (c.closest('.mr-panel') !== card || inScrollStrip(c)) return [];
    const r = c.getBoundingClientRect();
    if (r.right <= cb.right + 1 && r.left >= cb.left - 1) return [];
    return [
      {
        kind: 'outside-card',
        where: describeEl(c),
        detail: `sticks out of its card by ${Math.max(r.right - cb.right, cb.left - r.left).toFixed(0)}px`,
      },
    ];
  };
  const controlsInCard = (card: Element): LayoutIssue[] => {
    if (!visible(card)) return [];
    const cb = card.getBoundingClientRect();
    return [...card.querySelectorAll('button, a[href]')].flatMap((c) => controlOutside(c, card, cb));
  };

  // 5. A floating label keeps clear of the words above it. Measured from the
  //    baseline of those words to the top of the label's capitals (the label
  //    is scaled down, so its band is scaled the same way). Only words that
  //    overlap the label's columns and end above the label's capitals count
  //    (words beside it or under it are not "above"); the field's own words,
  //    an open menu and a bar that floats over the page are left out.
  const MIN_LABEL_GAP = 4;
  type Line = { node: Text; left: number; right: number; baseline: number };
  // Every line of words on the page, once: its columns and the baseline of its capitals.
  let all: Line[] | null = null;
  // Words in an open menu or in a bar that stays on the screen while the page scrolls lie over the form, not above a field.
  const isFloating = (node: Text): boolean => {
    if (node.parentElement!.closest('.cdk-overlay-container')) return true;
    let floating = false;
    for (let e: Element | null = node.parentElement; e && !floating; e = e.parentElement) floating = ['fixed', 'sticky'].includes(getComputedStyle(e).position);
    return floating;
  };
  const linesOf = (node: Text): Line[] => {
    const cap = capitals(node);
    if (!cap) return [];
    const rects = rectsOf(node).filter((r) => r.width > 0 && r.height > 0);
    return rects.map((r) => ({ node, left: r.left, right: r.right, baseline: r.top + (cap.bottom - rects[0].top) }));
  };
  const lines = (): Line[] => {
    if (all) return all;
    all = textNodesOf(document.body)
      .filter((node) => !isFloating(node))
      .flatMap(linesOf);
    return all;
  };
  // The label's first box and the top of its capitals, or null when it shows no words.
  const labelBand = (label: Element): { lrect: DOMRect; capTop: number } | null => {
    const lnode = textNodesOf(label)[0];
    if (!lnode) return null;
    const lrect = rectsOf(lnode).find((r) => r.width > 0 && r.height > 0);
    if (!lrect) return null;
    const lcs = getComputedStyle(lnode.parentElement!);
    ctx.font = `${lcs.fontStyle} ${lcs.fontWeight} ${lcs.fontSize} ${lcs.fontFamily}`;
    const lh = ctx.measureText('H');
    const scale = lrect.height / (lh.fontBoundingBoxAscent + lh.fontBoundingBoxDescent);
    return { lrect, capTop: lrect.top + (lh.fontBoundingBoxAscent - lh.actualBoundingBoxAscent) * scale };
  };
  const nearestAbove = (field: Element, lrect: DOMRect, capTop: number): { baseline: number; text: string } | null => {
    let nearest: { baseline: number; text: string } | null = null;
    for (const l of lines()) {
      if (field.contains(l.node)) continue;
      if (l.right <= lrect.left || l.left >= lrect.right) continue;
      if (l.baseline > capTop) continue;
      if (!nearest || l.baseline > nearest.baseline) nearest = { baseline: l.baseline, text: l.node.textContent!.trim().slice(0, 30) };
    }
    return nearest;
  };
  const labelTouch = (label: Element): LayoutIssue[] => {
    const field = label.closest('mat-form-field, .mat-mdc-form-field');
    if (!field || !visible(label) || !label.textContent?.trim()) return [];
    const band = labelBand(label);
    if (!band) return [];
    const { lrect, capTop } = band;
    const nearest = nearestAbove(field, lrect, capTop);
    if (!nearest || capTop - nearest.baseline >= MIN_LABEL_GAP) return [];
    return [
      {
        kind: 'label-touch',
        where: `<${field.tagName.toLowerCase()}> "${(field.textContent || '').replace(/\s+/g, ' ').trim().slice(0, 50)}"`,
        detail: `the label "${label.textContent!.trim()}" is ${(capTop - nearest.baseline).toFixed(1)}px under "${nearest.text}" (at least ${MIN_LABEL_GAP}px)`,
      },
    ];
  };

  // 6. A gear row's attunement chip is on the line of the other members of its marks group.
  const gearChipAlone = (chip: Element): LayoutIssue[] => {
    if (!visible(chip)) return [];
    const c = chip.getBoundingClientRect();
    const middle = c.top + c.height / 2;
    const apart = [...(chip.parentElement?.children ?? [])]
      .filter((m) => m !== chip && visible(m) && inFlow(m))
      .map((m) => m.getBoundingClientRect())
      .find((r) => middle > r.bottom + 1 || middle < r.top - 1);
    if (!apart) return [];
    return [
      {
        kind: 'chip-alone',
        where: describeEl(chip.closest('.gear-row') ?? chip),
        detail: `the chip's middle is at ${middle.toFixed(0)}px and a member of its group sits on a line from ${apart.top.toFixed(0)}px to ${apart.bottom.toFixed(0)}px: the chip sits on a line of its own`,
      },
    ];
  };

  // 7. The heading and the count of a section head share a baseline.
  const baselineOf = (el: Element): number | null => {
    const node = textNodesOf(el).filter((n) => n.parentElement!.closest('.mat-icon') === null)[0];
    if (!node) return null;
    return capitals(node)?.bottom ?? null;
  };
  const headBaseline = (head: Element): LayoutIssue[] => {
    if (!visible(head)) return [];
    const title = head.querySelector('.att__title');
    const count = head.querySelector('.att__count');
    if (!title || !count) return [];
    const a = baselineOf(title);
    const b = baselineOf(count);
    if (a === null || b === null || Math.abs(a - b) <= 1) return [];
    return [
      {
        kind: 'head-baseline',
        where: describeEl(head),
        detail: `the heading's baseline is at ${a.toFixed(1)}px and the count's at ${b.toFixed(1)}px (within 1px)`,
      },
    ];
  };

  // 8. A row marked data-one-line is one line.
  const wrappingTexts = (row: Element): Text[] =>
    textNodesOf(row).filter((n) => new Set(rectsOf(n).filter((q) => q.width > 0 && q.height > 0).map((q) => Math.round(q.top))).size > 1);
  // A wrap group that dropped to the second line is allowed; underName judges where it sits.
  const offLine = (boxes: Element[], first: DOMRect): Element[] =>
    boxes.filter((b) => {
      const r = b.getBoundingClientRect();
      return !b.hasAttribute('data-wrap-group') && (r.top > first.bottom - 1 || r.bottom < first.top + 1);
    });
  // A name squeezed is clipped by its own box, so the overlap check never sees it; 96px is its floor.
  const squeezedNames = (row: Element): Element[] =>
    [...row.querySelectorAll('[data-chip-ref]')].filter((n) => visible(n) && n.getBoundingClientRect().width < Math.min(96, n.scrollWidth) - 0.5);
  // What sits under the name's line: only wrap groups; the first starts at the name's x and the rest follow it on its line.
  const strayUnder = (n: Element): { c: Element; line: DOMRect }[] => {
    const line = n.getBoundingClientRect();
    const below = [...(n.parentElement?.children ?? [])].filter((c) => c !== n && visible(c) && inFlow(c) && c.getBoundingClientRect().top >= line.bottom - 1);
    const groups = below.filter((c) => c.hasAttribute('data-wrap-group'));
    const lead = groups[0];
    const strays = [
      ...below.filter((c) => !c.hasAttribute('data-wrap-group')),
      ...(lead && Math.abs(lead.getBoundingClientRect().left - line.left) > 1 ? [lead] : []),
      ...groups.slice(1).filter((c) => c.getBoundingClientRect().top >= lead.getBoundingClientRect().bottom - 1),
    ];
    return strays.map((c) => ({ c, line }));
  };
  const underName = (row: Element) => [...row.querySelectorAll('[data-chip-ref]')].flatMap(strayUnder);
  const buttonOf = (row: Element): Element | undefined => {
    const group = row.closest('[data-equal-width]');
    return group ? [...row.querySelectorAll(group.getAttribute('data-equal-width')!)].find(visible) : undefined;
  };
  // The main box's edge and the right edge of what it holds (a box that does not shrink would stick out of it).
  const mainRight = (main: Element): number => Math.max(main.getBoundingClientRect().right, ...[...main.children].filter(visible).map((c) => c.getBoundingClientRect().right));
  const oneLineRow = (row: Element): LayoutIssue[] => {
    if (!visible(row)) return [];
    const boxes = [...row.children].filter((c) => visible(c) && inFlow(c));
    if (boxes.length === 0) return [];
    const first = boxes[0].getBoundingClientRect();
    const wraps = wrappingTexts(row);
    const off = offLine(boxes, first);
    const squeezed = squeezedNames(row);
    const under = underName(row);
    const button = buttonOf(row);
    const right = mainRight(boxes[0]);
    const underButton = button && right > button.getBoundingClientRect().left + 0.5 ? button : undefined;
    const where = describeEl(row);
    const out: LayoutIssue[] = [];
    if (squeezed.length > 0) {
      out.push({
        kind: 'one-line',
        where,
        detail: `the name "${squeezed[0].textContent!.trim().slice(0, 30)}" is ${squeezed[0].getBoundingClientRect().width.toFixed(0)}px wide (at least 96px, or its whole text)`,
      });
    }
    if (under.length > 0) {
      out.push({
        kind: 'one-line',
        where,
        detail: `${describeEl(under[0].c)} is under the name's line and is not a wrap group that starts at the name's x (${under[0].line.left.toFixed(0)}px) with the rest of them on its line`,
      });
    }
    if (underButton) {
      out.push({
        kind: 'one-line',
        where,
        detail: `the row's words end at ${right.toFixed(0)}px, over ${describeEl(underButton)} that starts at ${underButton.getBoundingClientRect().left.toFixed(0)}px`,
      });
    }
    if (wraps.length > 0 || off.length > 0) {
      out.push({
        kind: 'one-line',
        where,
        detail: wraps.length > 0 ? `the words "${wraps[0].textContent!.trim().slice(0, 30)}" wrap onto a second line` : `${describeEl(off[0])} sits on another line than ${describeEl(boxes[0])}`,
      });
    }
    return out;
  };

  // 9. A box marked data-whole shows each item whole or not at all.
  const cutItem = (item: Element, box: Element, edge: DOMRect): LayoutIssue[] => {
    const r = item.getBoundingClientRect();
    if (r.top >= edge.bottom - 1 || (r.right <= edge.right + 0.5 && r.left >= edge.left - 0.5)) return [];
    return [
      {
        kind: 'cut',
        where: describeEl(box),
        detail: `"${(item.textContent ?? '').trim().slice(0, 30) || item.tagName.toLowerCase()}" spans ${r.left.toFixed(0)}px to ${r.right.toFixed(0)}px in a box from ${edge.left.toFixed(0)}px to ${edge.right.toFixed(0)}px: it is drawn cut`,
      },
    ];
  };
  const wholeBox = (box: Element): LayoutIssue[] => {
    if (!visible(box)) return [];
    const edge = box.getBoundingClientRect();
    return [...box.children].flatMap((item) => cutItem(item, box, edge));
  };

  // 10. The elements a group marks have one width.
  const equalWidth = (group: Element): LayoutIssue[] => {
    if (!visible(group)) return [];
    const widths = [...group.querySelectorAll(group.getAttribute('data-equal-width')!)]
      .filter(visible)
      .map((el) => ({ el, w: el.getBoundingClientRect().width }));
    if (widths.length < 2) return [];
    const min = widths.reduce((a, b) => (b.w < a.w ? b : a));
    const max = widths.reduce((a, b) => (b.w > a.w ? b : a));
    if (max.w - min.w <= 1) return [];
    return [
      {
        kind: 'unequal-width',
        where: describeEl(group),
        detail: `${describeEl(max.el)} is ${max.w.toFixed(1)}px wide and ${describeEl(min.el)} ${min.w.toFixed(1)}px (equal within 1px)`,
      },
    ];
  };

  // 11. A marked chip is on the middle of the capitals of its row's words.
  const chipOnCapitals = (chip: Element): LayoutIssue[] => {
    if (!visible(chip)) return [];
    const ref = chip.closest('[data-chip-row]')?.querySelector('[data-chip-ref]');
    const node = ref && visible(ref) ? textNodesOf(ref)[0] : null;
    const cap = node ? capitals(node) : null;
    if (!cap) return [];
    const c = chip.getBoundingClientRect();
    if (!ref || c.top >= ref.getBoundingClientRect().bottom - 1) return [];
    const diff = Math.abs(c.top + c.height / 2 - (cap.top + cap.bottom) / 2);
    if (diff <= 2) return [];
    return [
      {
        kind: 'chip-baseline',
        where: describeEl(chip),
        detail: `the chip's middle is ${diff.toFixed(1)}px from the middle of the capitals of its row's words (within 2px)`,
      },
    ];
  };

  // 12. A name cut with an ellipsis while the row's main box has room left.
  const freeRoom = (main: Element, line: DOMRect): number => {
    const box = main.getBoundingClientRect();
    const gap = parseFloat(getComputedStyle(main).columnGap) || 0;
    const items = [...main.children]
      .filter((c) => visible(c) && inFlow(c) && c.getBoundingClientRect().width > 0 && c.getBoundingClientRect().top < line.bottom - 1)
      .map((c) => c.getBoundingClientRect())
      .sort((a, b) => a.left - b.left);
    return Math.max(
      ...items.map((r, i) => (i === 0 ? 0 : r.left - items[i - 1].right - gap)),
      items.length > 0 ? box.right - items[items.length - 1].right : 0,
    );
  };
  const nameCutWithRoom = (row: Element): LayoutIssue[] => {
    if (!visible(row)) return [];
    const cut = [...row.querySelectorAll('[data-chip-ref]')].find((n) => visible(n) && n.scrollWidth > n.clientWidth);
    const main = cut?.parentElement;
    if (!cut || !main) return [];
    const free = freeRoom(main, cut.getBoundingClientRect());
    if (free <= 4) return [];
    return [
      {
        kind: 'name-cut-with-room',
        where: describeEl(row),
        detail: `the name "${cut.textContent!.trim().slice(0, 30)}" is cut with an ellipsis while its row has ${free.toFixed(1)}px free (at most 4px)`,
      },
    ];
  };

  // 13. A chip legend wraps by whole items.
  const legendItem = (item: Element, box: DOMRect): LayoutIssue[] => {
    const r = item.getBoundingClientRect();
    const chip = item.querySelector('.legend__chip, .bonus-chip, [data-legend-chip]');
    const oneLine = chip ? chip.getBoundingClientRect().height + 4 : 28;
    if (r.height <= oneLine && r.right <= box.right + 1 && r.left >= box.left - 1) return [];
    return [
      {
        kind: 'legend-broken',
        where: describeEl(item),
        detail: `the legend's item is ${r.height.toFixed(1)}px tall (at most ${oneLine.toFixed(1)}px) and spans ${r.left.toFixed(1)}-${r.right.toFixed(1)}px in a legend that spans ${box.left.toFixed(1)}-${box.right.toFixed(1)}px: a legend wraps by whole items`,
      },
    ];
  };
  const legendWraps = (legend: Element): LayoutIssue[] => {
    if (!visible(legend)) return [];
    const box = legend.getBoundingClientRect();
    return [...legend.children].flatMap((item) => legendItem(item, box));
  };

  collect('mat-icon, .mat-icon', iconMiddle);
  collect('mat-icon, .mat-icon', iconBesideWords);
  collect('button, a.mat-mdc-button-base, .mat-mdc-chip', controlCentre);
  collect('mat-icon, .mat-icon', textOverIcon);
  collect('mat-radio-button, mat-checkbox', tileEdges);
  collect('.mr-panel', controlsInCard);
  collect('.gear-row__att', gearChipAlone);
  collect('.att__head', headBaseline);
  collect('[data-one-line]', oneLineRow);
  collect('[data-whole]', wholeBox);
  collect('[data-equal-width]', equalWidth);
  collect('[data-chip]', chipOnCapitals);
  collect('[data-one-line]', nameCutWithRoom);
  collect('[data-chip-legend]', legendWraps);
  collect('.mdc-floating-label--float-above', labelTouch);
  return issues;
}

/** One line per misplaced piece on the screen as it is now. */
export async function layoutIssues(page: Page, screen: string): Promise<string[]> {
  await page.evaluate(() => document.fonts.ready);
  const issues = await page.evaluate(auditLayout);
  return issues.map((i) => `${screen}: ${i.kind} ${i.where}: ${i.detail}`);
}

/** Lists one line per misplaced piece on the screen as it is now. A soft
 * check: the test goes on to its next screens and fails at the end, so one
 * run shows every screen's findings. */
export async function expectAligned(page: Page, screen: string): Promise<void> {
  expect.soft(await layoutIssues(page, screen)).toEqual([]);
}

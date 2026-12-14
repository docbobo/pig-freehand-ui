# A UI-only extraction

Decision (2026-12-14): this repository ships only the presentation half of
pig-freehand, taken from that rig on 2026-12-14. The thread, footer, prompt
gutter, theme and their tests are copied from it; the harness extension, the
shared transcript wire module, the FreeHand prompt, the <code>bash</code> tool
and the context block are not.

The split follows the line the original rig's ADR-0001 already drew: the
harness changes what the model sees, the UI changes what the person sees. The
UI was already reading its live state from PiG's host events and taking only
two things from the harness: the transcript file for replay and the footer's
totals from the event bus. Removing both leaves a component that can sit on
any Piglet.

## Considered options

- **Copy the whole rig and delete files later.** Carries the harness, the
  prompt and the transcript module into every Piglet, and makes the seam hard
  to see. Rejected.
- **Keep the transcript replay for compatibility.** A Piglet with a different
  context strategy has no such file, so the UI would start empty on resume.
  Rejected.
- **Make the UI a library with no extension factory.** More flexible, but
  every Piglet would repeat the session wiring, overlay mount, footer install
  and exit dump. The conventional <code>func Extension()</code> factory is the
  useful unit.

## Consequences

- The module depends only on the PiG SDK. It imports no sibling module.
- The visual code is unchanged where it did not touch the harness, so the
  behaviour and its tests carry over.
- The kit needs only APIs present in the PiG 1.9.0 SDK (0.9.5). The original
  rig's exact host-dock call was replaced by its local editor estimate, which
  was already the fallback.
- A harness that wants its own footer figures publishes them on the event bus;
  the payload is documented in <code>contract.go</code> and the README.
- The original rig can still use this extension: the old channel names are
  heard as aliases.

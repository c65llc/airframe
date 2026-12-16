# Narrow inspector dismissal

Issue #319. Below the existing 1000px overlay breakpoint, show a labeled native
close button inside the right pane. Preserve wide header/tab layout. Closing the
currently shown pane returns focus to the visible main content container and keeps
its scroll/draft state. A stale close handler must not reopen or switch a newer
pane. Reuse the existing close icon and button styles; no new tokens/dependencies.
Verify resize, real pointer dismissal, focus, edit/Preview/Save and accessibility
across the three existing browser projects. The narrow toolbar uses native horizontal overflow and retains control widths;
its project menu must not overlap the first navigation link (the initial Axe
check reproduced an obscured target in all three browsers). Native packaged
desktop interaction remains separate.

Review refinement: keep the project menu outside a controls-only scrollport, so
its dropdown remains visible and pointer reachable at both 900px and 390px.
The entire toolbar must retain visible vertical overflow.

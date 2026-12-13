# Documentation keyboard plan

1. Reproduce the missing explicit focus affordance using the installed production
   renderer and retain the existing CI axe failure; verify the page in a full build.
2. Add tabindex through Expressive Code’s existing rendered-block AST hook.
3. Rebuild; verify keyboard scrolling, inspect the focus screenshot and run the
   full website gate. Record the tested commit and remaining manual limits.

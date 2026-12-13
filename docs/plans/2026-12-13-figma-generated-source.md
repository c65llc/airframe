# Generated Figma source fix

1. Reproduce build→reload→lint discovery and authored-source collision failures before implementation.
2. Share Figma output paths through config; distinguish generated native modes from authored source before canonical parsing. Reject Figma output paths colliding with loaded source files.
3. Check malformed and authored files remain visible, output prefix boundaries, no-source projects, full local gates and review.

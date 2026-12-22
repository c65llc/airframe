# Bind native import preview approval

Part of #145. Return an opaque PlanVersion binding the exact consumed native input version, explicit mapping/platform/file/lock choices and input selection, original canonical sources, proposed source/generated writes, lint, mappings, findings and proof. Frame/hash large file maps directly rather than making another encoded copy. Normalize choice maps deterministically; keep raw option bytes distinct. Seal the intent privately.

CheckFigmaImportVersion requires a nonempty expected version from a previously reviewed preview, a freshly replanned proposal, and unchanged proposal data. It rejects fabricated/tampered public plans. This check grants no write access and does not replace reloading/replanning immediately before a root-confined apply. Ownership, force/dry-run and filesystem persistence remain the following adapter layer.

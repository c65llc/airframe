# Native project config lifecycle verification

Related: #345. Ownership/error-isolation unit tests failed first. The actual
existing panel deletion case also failed on parent production code under a
startup recursive watcherExclude for the owned gone fixture: 19 passed, one failed
at the original 30-second wait. The test assertion/order/deadline stayed intact.

A first focused SDK watcher passed units but still failed the native case. Trace
logging showed the OS delete, followed by SDK “ignored (not included)”; diagnostic
source overlays were restored and trace logs retained. The final native directory
watcher passes the same stronger environment: all 20 panel cases pass, with
held-write/read refusal, clean buffers and following a valid project preserved.

The original intermittent failure was not traced at event time; this proves and
fixes the reproduced recursive-exclusion path, not its unseen initial trigger.
Final complete web/native gates and exact source identity are in the PR. Windows,
Linux and virtual-provider behavior require their matching CI/manual evidence.
No deadline relaxation, retry/skip, private API, polling, dependency or CI change.

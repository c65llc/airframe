# WinUI validation progress

Related: #409. The actual Windows CI failure on Airframe #408 completed the
native WinUI build and timed out awaiting the validation report. The new
lifecycle markers identify the last managed stage reached, independent of the
existing complete report. Both the positive and deliberately invalid dictionary
runs must report the lifecycle markers. Existing exit codes, exact check count,
negative case and 45-second deadline remain required.

The macOS agent cannot execute WinUI or PowerShell. Windows CI must verify the
new runtime markers and any recurrence of the original startup timeout before
this investigation can be closed.

# Inherited inspector accessibility test budget

Part of #207. A real Firefox failure supplied the red case: the combined functional and accessibility scenario exceeded 30 seconds under concurrent browser load, after reaching the correct final state. The trace showed the axe scan consumed about 13.5 seconds.

The scan now has an independent test. It still opens the inherited accent inspector and requires zero axe violations. The original functional scenario retains all its assertions for ownership, read-only base tokens, editable local tokens and the base edit page. The default timeout, retry policy and browser coverage remain unchanged.

Exact commands, commit and results are recorded in the PR. No app behavior is changed. This improves the measured cumulative budget issue; it cannot guarantee a test runner will finish under arbitrary host resource starvation.

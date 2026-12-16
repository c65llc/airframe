# Runtime minimum delivery

1. Write failing lossless-draft unit tests and rendered round-trip assertions.
2. Add a thin draft helper and native input; reuse canonical validation and save.
3. Run the full web build/test gate through the shared browser lease, focused
   Playwright across configured browsers, and relevant Go/design checks.
4. Record rendered evidence and limits; draft PR, current-head clean review and
   all required CI before protected merge. No new jobs or dependencies.

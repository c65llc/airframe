# Metadata proof implementation

1. Write failing public checker tests using the real metadata planner/editor and tampered selected/unselected fields.
2. Capture independent immutable metadata expectations, validate the value-only stage, and compare the final known model without values or formatting lines.
3. Exercise scopes' nil/empty distinction, expected tier changes, mutable public requests, missing/extra tokens and invalid proof inputs. Run scoped race and full local gates before review.

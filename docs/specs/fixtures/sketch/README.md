# Sketch compatibility probes

`generate_probe.py` creates three original, schema-146 archives using Python's
standard library. Run it in a scratch directory and compare those outputs with
the three portable fixtures in this folder. All names and artwork are synthetic.

```sh
python3 generate_probe.py /tmp/airframe-sketch-probes
```

The MIT-licensed `sketch-hq-sketch-file-format-6.5.0.tgz` is the unchanged
published npm archive, SHA-256
`c0eec578a7ece291a88aeac010fad8258c3ca3663b5e39c3c2baef8509beff6f`.
The upstream [license](https://github.com/sketch-hq/sketch-document/blob/main/LICENSE)
is included. Go tests consume the schemas locally from that archive and check
all four generated ZIP JSON entries; no new runtime dependency is introduced.

The three `native-197-*.sketch` files are the actual native CLI save results
from Sketch 2026.4.2 (238559). `probe-frame.png` is the original exported
124 × 84 frame. A subsequent editor-assisted verification should supply
interactive Stack and library-switching evidence.

// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

import { useRef } from "preact/hooks";

import type { Curve } from "./dtcg.ts";

const SIZE = 96;
/** Room above and below the box for a curve that overshoots. */
const MARGIN = 28;

/**
 * CurvePreview draws an easing curve, time across and progress up, and with
 * a duration plays it: a dot travels with the timing the token gives.
 */
export function CurvePreview({ curve, duration, delay }: { curve: Curve; duration?: number; delay?: number }) {
  const dot = useRef<HTMLSpanElement>(null);
  const [x1, y1, x2, y2] = curve;
  const at = (x: number, y: number) => `${x * SIZE} ${MARGIN + (1 - y) * SIZE}`;
  const total = (duration ?? 0) + (delay ?? 0);
  const play = () => {
    const track = dot.current?.parentElement;
    if (!dot.current || !track || typeof dot.current.animate !== "function") return;
    const distance = track.clientWidth - dot.current.offsetWidth;
    dot.current.animate(
      [{ transform: "translateX(0)" }, { transform: `translateX(${distance}px)` }],
      { duration: duration ?? 0, delay: delay ?? 0, easing: `cubic-bezier(${curve.join(",")})`, fill: "both" },
    );
  };
  return (
    <div class="curve">
      <svg class="curve__plot" viewBox={`-4 0 ${SIZE + 8} ${SIZE + MARGIN * 2}`} width={SIZE + 8} height={SIZE + MARGIN * 2} role="img"
        aria-label={`Easing curve ${curve.join(", ")}`}>
        <path class="curve__box" d={`M${at(0, 0)} L${at(1, 0)} M${at(0, 1)} L${at(1, 1)}`} />
        <path class="curve__handle" d={`M${at(0, 0)} L${at(x1, y1)} M${at(1, 1)} L${at(x2, y2)}`} />
        <path class="curve__line" d={`M${at(0, 0)} C${at(x1, y1)} ${at(x2, y2)} ${at(1, 1)}`} />
      </svg>
      {total > 0 ? (
        <div class="curve__play">
          <button type="button" class="button button--small" onClick={play}>Play</button>
          <span class="curve__track" aria-hidden="true"><span ref={dot} class="curve__dot" /></span>
          <span class="field__hint">{duration} ms{delay ? ` after ${delay} ms` : ""}</span>
        </div>
      ) : null}
    </div>
  );
}

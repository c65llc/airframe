// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

import React from 'react';
import type { Meta, StoryObj } from '@storybook/react-vite';
function ModeSample() { return <button id="mode-sample" style={{ background: 'var(--bg-control)', padding: 'var(--space-3)' }}>Mode toolbar verification</button> }
const meta = { title: 'Fixture/Modes', component: ModeSample } satisfies Meta<typeof ModeSample>;
export default meta;
export const Default: StoryObj<typeof meta> = {};

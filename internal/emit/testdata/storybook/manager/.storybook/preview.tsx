// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

import React from 'react';
import './tokens.css';
import { definePreview } from '@storybook/react-vite';
import { globalTypes, initialGlobals, withAirframeModes } from './airframe-modes';
document.documentElement.setAttribute('data-unrelated', 'keep');
document.documentElement.classList.add('unrelated');
export default definePreview({ globalTypes, initialGlobals, decorators: [withAirframeModes] });

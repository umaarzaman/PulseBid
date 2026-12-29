import { describe, expect, it } from 'vitest';
import { formatMicros } from './api';

describe('formatMicros', () => {
  it('formats micro-dollars to USD string', () => {
    expect(formatMicros(1_500_000)).toBe('$1.50');
    expect(formatMicros(0)).toBe('$0.00');
    expect(formatMicros(250_000)).toBe('$0.25');
  });
});

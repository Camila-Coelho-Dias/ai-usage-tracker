import { lastMonths } from './last-months';

describe('lastMonths', () => {
  it('lista 12 meses a partir do atual, atravessando o ano', () => {
    const months = lastMonths(new Date('2026-02-10T12:00:00Z'));

    expect(months).toHaveLength(12);
    expect(months[0]).toEqual({ value: '2026-02', label: 'fevereiro de 2026' });
    expect(months[2].value).toBe('2025-12');
    expect(months[11].value).toBe('2025-03');
  });
});

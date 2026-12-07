import {
  NBSP,
  buildHeadline,
  formatCount,
  formatCompact,
  formatPercent,
  formatPrice,
  linePath,
  trendClass,
} from './format';

const plain = (text: string) => text.replaceAll(NBSP, ' ');

describe('format', () => {
  it('formatea precios en es-PY', () => {
    expect(formatPrice(46980)).toBe('$46.980,00');
    expect(formatPrice(0.9994)).toBe('$0,9994');
  });

  it('abrevia montos sin usar B', () => {
    expect(plain(formatCompact(1.81e12))).toBe('$1,81 billones');
    expect(plain(formatCompact(164.68e9))).toBe('$164,7 mil M');
    expect(plain(formatCompact(804.5e6))).toBe('$804,5 M');
  });

  it('formatea porcentajes con signo y espacio', () => {
    expect(plain(formatPercent(7.87))).toBe('+7,87 %');
    expect(plain(formatPercent(-22.61))).toBe('−22,61 %');
    expect(plain(formatPercent(0))).toBe('0,00 %');
  });

  it('cuenta sin decimales', () => {
    expect(formatCount(4)).toBe('4');
    expect(formatCount(1334)).toBe('1.334');
  });

  it('elige el chip según la variación', () => {
    expect(trendClass(1)).toBe('chip-up');
    expect(trendClass(-1)).toBe('chip-down');
    expect(trendClass(0.001)).toBe('chip-flat');
  });

  it('arma el titular con los datos', () => {
    const headline = buildHeadline('Bitcoin', 7.87, -22.61);
    expect(plain(`${headline.name} ${headline.verb} ${headline.day}${headline.rest}`)).toBe(
      'Bitcoin sube 7,87 % hoy, pero sigue 22,6 % abajo en la semana.',
    );
    const down = buildHeadline('Ethereum', -3.1, -10);
    expect(plain(`${down.verb} ${down.day}${down.rest}`)).toBe('baja 3,10 % hoy y acumula 10,0 % de baja en la semana.');
  });

  it('no separa el número de su unidad', () => {
    expect(formatPercent(1)).toContain(NBSP + '%');
    expect(formatCompact(2e9)).toContain(NBSP + 'mil' + NBSP + 'M');
  });

  it('genera trazos SVG', () => {
    expect(linePath([1, 2], 100, 10, 0)).toBe('M0.0 10.0 L100.0 0.0');
    expect(linePath([1], 100, 10)).toBe('');
  });
});

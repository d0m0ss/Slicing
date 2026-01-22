/**
 * Форматирование чисел для отображения
 */

/**
 * Форматирует число как цену (2 знака после запятой, разделитель тысяч)
 */
export function formatPrice(value: number): string {
  return new Intl.NumberFormat('ru-RU', {
    style: 'currency',
    currency: 'RUB',
    minimumFractionDigits: 2,
    maximumFractionDigits: 2,
  }).format(value);
}

/**
 * Форматирует число с разделителем тысяч
 */
export function formatNumber(value: number): string {
  return new Intl.NumberFormat('ru-RU').format(value);
}

/**
 * Форматирует площадь (мм²) в читаемый вид
 */
export function formatArea(value: number): string {
  if (value >= 1_000_000) {
    return `${(value / 1_000_000).toFixed(2)} м²`;
  }
  return `${formatNumber(value)} мм²`;
}

/**
 * Форматирует проценты
 */
export function formatPercent(value: number, total: number): string {
  if (total === 0) return '0%';
  return `${((value / total) * 100).toFixed(1)}%`;
}

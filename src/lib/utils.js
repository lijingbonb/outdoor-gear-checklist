import { twMerge } from 'tailwind-merge';

export function cn(...classes) {
  return twMerge(classes.filter(Boolean).join(' '));
}

// 金额格式化：始终保留两位小数（无小数补 .00），并消除浮点噪声。
// 535 → "535.00"，2678.25 → "2678.25"，33.339999999999996 → "33.34"。
export function formatMoney(n) {
  return (Number(n) || 0).toFixed(2);
}

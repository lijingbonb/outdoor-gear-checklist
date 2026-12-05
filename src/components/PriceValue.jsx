import React from 'react';
import { formatMoney } from '../lib/utils';

// 分类小计价格：¥ 紧贴数字，整块「¥2678.25」右对齐 + 等宽数字；
// 两位小数让各行小数点/右边缘成列，¥ 与数字之间零间距。
export default function PriceValue({ value, width = 'w-14', className = '' }) {
  return (
    <span
      className={`inline-block ${width} text-right tabular-nums whitespace-nowrap flex-shrink-0 ${className}`}
    >{`¥${formatMoney(value)}`}</span>
  );
}

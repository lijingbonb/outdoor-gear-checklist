import * as React from 'react';
import { cva } from 'class-variance-authority';

import { cn } from '../lib/utils';

const badgeVariants = cva(
  'inline-flex items-center rounded-md font-medium transition-colors focus:outline-none focus:ring-2 focus:ring-offset-2',
  {
    variants: {
      variant: {
        default:
          'bg-neutral-900 text-white hover:bg-neutral-800',
        secondary:
          'bg-neutral-100 text-neutral-700 border border-neutral-200 hover:bg-neutral-200',
        destructive:
          'bg-red-50 text-red-700 border border-red-200 hover:bg-red-100',
        success:
          'bg-emerald-50 text-emerald-700 border border-emerald-200 hover:bg-emerald-100',
        outline: 'text-neutral-700 border border-neutral-200 hover:bg-neutral-50',
        warning:
          'bg-amber-50 text-amber-700 border border-amber-200 hover:bg-amber-100',
        info:
          'bg-neutral-100 text-neutral-700 border border-neutral-200 hover:bg-neutral-200',
      },
      size: {
        xs: 'px-2 py-0.5 text-xs',
        sm: 'px-2.5 py-1 text-xs',
        md: 'px-3 py-1.5 text-sm',
        lg: 'px-3.5 py-1.5 text-sm',
      },
    },
    defaultVariants: {
      variant: 'secondary',
      size: 'sm',
    },
  }
);

function Badge({ className, variant, size, ...props }) {
  return <div className={cn(badgeVariants({ variant, size }), className)} {...props} />;
}

export { Badge, badgeVariants };

import * as React from 'react';
import { Slot } from '@radix-ui/react-slot';
import { cva } from 'class-variance-authority';

import { cn } from '../lib/utils';

const buttonVariants = cva(
  'inline-flex items-center justify-center whitespace-nowrap rounded-lg text-sm font-medium ring-offset-background transition-colors focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-offset-2 disabled:pointer-events-none disabled:opacity-50 disabled:cursor-not-allowed active:scale-95',
  {
    variants: {
      variant: {
        // 单色主操作：近黑底 + 白字（OpenAI 标志性主按钮）
        default:
          'bg-neutral-900 text-white hover:bg-neutral-800 active:bg-neutral-700 focus-visible:ring-neutral-900/30',
        // 删除：克制的红色描边按钮
        destructive:
          'bg-white text-red-600 border border-neutral-200 hover:bg-red-50 hover:border-red-200 focus-visible:ring-red-500/30',
        outline:
          'border border-neutral-300 bg-white text-neutral-800 hover:bg-neutral-50 hover:text-neutral-900 focus-visible:ring-neutral-900/20',
        secondary:
          'bg-neutral-100 text-neutral-900 hover:bg-neutral-200 focus-visible:ring-neutral-900/20',
        ghost:
          'text-neutral-600 hover:bg-neutral-100 hover:text-neutral-900 focus-visible:ring-neutral-900/15',
        link: 'text-neutral-900 underline-offset-4 hover:underline focus-visible:ring-neutral-900/20 rounded-none',
      },
      size: {
        default: 'h-10 px-4 py-2',
        sm: 'h-8 rounded-md px-3 text-xs',
        lg: 'h-12 rounded-lg px-6 text-base',
        icon: 'h-10 w-10',
      },
    },
    defaultVariants: {
      variant: 'default',
      size: 'default',
    },
  }
);

const Button = React.forwardRef(
  ({ className, variant, size, asChild = false, ...props }, ref) => {
    const Comp = asChild ? Slot : 'button';
    return (
      <Comp
        className={cn(buttonVariants({ variant, size, className }))}
        ref={ref}
        {...props}
      />
    );
  }
);
Button.displayName = 'Button';

export { Button, buttonVariants };

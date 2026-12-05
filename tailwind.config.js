module.exports = {
  content: ['./public/**/*.html', './src/**/*.{js,jsx}'],
  darkMode: false,
  theme: {
    extend: {
      colors: {
        // CSS variable-based semantic colors
        primary: 'var(--primary)',
        'primary-dark': 'var(--primary-dark)',
        'primary-light': 'var(--primary-light)',
        secondary: 'var(--secondary)',
        'secondary-light': 'var(--secondary-light)',

        success: 'var(--success)',
        'success-light': 'var(--success-light)',
        warning: 'var(--warning)',
        'warning-light': 'var(--warning-light)',
        error: 'var(--error)',
        'error-light': 'var(--error-light)',
        info: 'var(--info)',
        'info-light': 'var(--info-light)',

        background: 'var(--background)',
        surface: 'var(--surface)',
        'surface-variant': 'var(--surface-variant)',
        outline: 'var(--outline)',
        'outline-variant': 'var(--outline-variant)',
        foreground: 'var(--foreground)',
        'on-surface': 'var(--on-surface)',
        'on-surface-variant': 'var(--on-surface-variant)',

        // shadcn/ui colors
        border: 'var(--outline)',
        input: 'var(--surface)',
        ring: 'var(--primary)',
        muted: 'var(--surface-variant)',
        'muted-foreground': 'var(--on-surface-variant)',
        'primary-foreground': '#ffffff',
        'secondary-foreground': '#ffffff',
        'destructive': 'var(--error)',
        'destructive-foreground': '#fafafa',
        'accent-foreground': '#ffffff',
      },

      // Typography scale
      fontSize: {
        // Display tier (headlines)
        'display-lg': ['2.25rem', { lineHeight: '2.5rem', fontWeight: 700 }],
        'display-md': ['1.875rem', { lineHeight: '2.25rem', fontWeight: 700 }],
        'display-sm': ['1.5rem', { lineHeight: '2rem', fontWeight: 700 }],

        // Headline tier
        'headline-lg': ['1.25rem', { lineHeight: '1.75rem', fontWeight: 600 }],
        'headline-md': ['1rem', { lineHeight: '1.5rem', fontWeight: 600 }],
        'headline-sm': ['0.875rem', { lineHeight: '1.25rem', fontWeight: 600 }],

        // Body tier
        'body-lg': ['1rem', { lineHeight: '1.625rem', fontWeight: 400 }],
        'body-md': ['0.875rem', { lineHeight: '1.375rem', fontWeight: 400 }],
        'body-sm': ['0.75rem', { lineHeight: '1.25rem', fontWeight: 400 }],

        // Label tier
        'label-lg': ['0.875rem', { lineHeight: '1.25rem', fontWeight: 500 }],
        'label-md': ['0.75rem', { lineHeight: '1rem', fontWeight: 500 }],
        'label-sm': ['0.625rem', { lineHeight: '0.875rem', fontWeight: 500 }],
      },

      backdropBlur: {
        glass: '10px',
      },

      // Shadow system
      boxShadow: {
        xs: '0 1px 2px 0 rgba(0, 0, 0, 0.05)',
        sm: '0 1px 3px 0 rgba(0, 0, 0, 0.1), 0 1px 2px 0 rgba(0, 0, 0, 0.06)',
        md: '0 4px 6px -1px rgba(0, 0, 0, 0.1), 0 2px 4px -1px rgba(0, 0, 0, 0.06)',
        lg: '0 10px 15px -3px rgba(0, 0, 0, 0.1), 0 4px 6px -2px rgba(0, 0, 0, 0.05)',
        xl: '0 20px 25px -5px rgba(0, 0, 0, 0.1), 0 10px 10px -5px rgba(0, 0, 0, 0.04)',
      },

      keyframes: {
        'accordion-down': {
          from: { height: 0 },
          to: { height: 'var(--radix-accordion-content-height)' },
        },
        'accordion-up': {
          from: { height: 'var(--radix-accordion-content-height)' },
          to: { height: 0 },
        },
      },

      animation: {
        'accordion-down': 'accordion-down 0.2s ease-out',
        'accordion-up': 'accordion-up 0.2s ease-out',
      },
    },
  },

  plugins: [],
};

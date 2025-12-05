import * as React from 'react'
import { cn } from '@/lib/utils'

export interface ButtonProps extends React.ButtonHTMLAttributes<HTMLButtonElement> {
  variant?: 'default' | 'outline' | 'ghost' | 'secondary' | 'neon'
  size?: 'default' | 'sm' | 'lg'
}

const Button = React.forwardRef<HTMLButtonElement, ButtonProps>(
  ({ className, variant = 'default', size = 'default', ...props }, ref) => {
    const baseStyles = 'inline-flex items-center justify-center rounded-lg font-semibold transition-all duration-200 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-offset-2 focus-visible:ring-offset-[#09090b] disabled:pointer-events-none disabled:opacity-50 disabled:cursor-not-allowed'
    
    const variants = {
      default: 'bg-[#00d9ff] text-[#09090b] hover:bg-[#00b8d9] hover:shadow-[0_0_20px_rgba(0,217,255,0.4)] active:scale-95',
      outline: 'border-2 border-white/20 bg-transparent text-white hover:bg-white/5 hover:border-[#00d9ff] hover:text-[#00d9ff]',
      ghost: 'text-white hover:bg-white/10 hover:text-[#00d9ff]',
      secondary: 'bg-[#b026ff] text-white hover:bg-[#9a1fe6] hover:shadow-[0_0_20px_rgba(176,38,255,0.4)] active:scale-95',
      neon: 'bg-gradient-to-r from-[#00d9ff] to-[#b026ff] text-[#09090b] font-bold hover:shadow-[0_0_30px_rgba(0,217,255,0.5)] active:scale-95',
    }
    
    const sizes = {
      default: 'h-11 px-6 py-2.5 text-sm',
      sm: 'h-9 px-4 text-xs',
      lg: 'h-14 px-8 text-base',
    }

    return (
      <button
        className={cn(
          baseStyles,
          variants[variant],
          sizes[size],
          className
        )}
        ref={ref}
        {...props}
      />
    )
  }
)
Button.displayName = 'Button'

export { Button }


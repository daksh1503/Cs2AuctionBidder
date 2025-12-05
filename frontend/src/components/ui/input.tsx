import * as React from 'react'
import { cn } from '@/lib/utils'

export interface InputProps extends React.InputHTMLAttributes<HTMLInputElement> {}

const Input = React.forwardRef<HTMLInputElement, InputProps>(
  ({ className, type, style, ...props }, ref) => {
    return (
      <input
        type={type}
        className={cn(
          'flex h-12 w-full rounded-lg border-2 border-white/10 bg-black/20 !pl-5 !pr-4 py-3 text-sm text-white placeholder:text-gray-400 placeholder:opacity-100 backdrop-blur-sm transition-all duration-200 file:border-0 file:bg-transparent file:text-sm file:font-medium focus-visible:outline-none focus-visible:border-[#00d9ff] focus-visible:ring-2 focus-visible:ring-[#00d9ff]/20 focus-visible:ring-offset-2 focus-visible:ring-offset-[#09090b] disabled:cursor-not-allowed disabled:opacity-50 hover:border-white/20',
          className
        )}
        style={{
          paddingLeft: '1.25rem', // 20px (pl-5)
          paddingRight: '1rem', // 16px (pr-4)
          ...style,
        }}
        ref={ref}
        {...props}
      />
    )
  }
)
Input.displayName = 'Input'

export { Input }


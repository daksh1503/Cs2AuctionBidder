'use client'

import { Toaster as Sonner } from 'sonner'

type ToasterProps = React.ComponentProps<typeof Sonner>

const Toaster = ({ ...props }: ToasterProps) => {
  return (
    <Sonner
      theme="dark"
      className="toaster group"
      toastOptions={{
        classNames: {
          toast:
            'group toast group-[.toaster]:bg-[#12121a] group-[.toaster]:text-white group-[.toaster]:border-white/10 group-[.toaster]:shadow-lg',
          description: 'group-[.toast]:text-gray-400',
          actionButton:
            'group-[.toast]:bg-[#00d9ff] group-[.toast]:text-[#09090b]',
          cancelButton:
            'group-[.toast]:bg-white/10 group-[.toast]:text-gray-400',
        },
      }}
      {...props}
    />
  )
}

export { Toaster }


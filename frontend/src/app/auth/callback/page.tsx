'use client'

import { useEffect, useState } from 'react'
import { useRouter, useSearchParams } from 'next/navigation'
import Link from 'next/link'
import { motion } from 'framer-motion'
import { CheckCircle, XCircle, Loader2 } from 'lucide-react'
import { authApi } from '@/app/api/auth'
import { Button } from '@/components/ui/button'
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card'

export default function AuthCallbackPage() {
  const router = useRouter()
  const searchParams = useSearchParams()
  const [status, setStatus] = useState<'loading' | 'success' | 'error'>('loading')
  const [errorMessage, setErrorMessage] = useState<string>('')

  useEffect(() => {
    const handleCallback = async () => {
      const token = searchParams.get('token')
      const error = searchParams.get('error')

      // Handle error case
      if (error) {
        setStatus('error')
        // Decode the error message
        const decodedError = decodeURIComponent(error)
        setErrorMessage(decodedError || 'Authentication failed. Please try again.')
        return
      }

      // Handle success case with token
      if (token) {
        try {
          // Store token first
          localStorage.setItem('token', token)
          
          // Fetch user information
          try {
            const user = await authApi.me(token)
            localStorage.setItem('user', JSON.stringify(user))
          } catch (userErr: any) {
            // If /auth/me fails, we still have the token, so continue
            // The user can be fetched later when needed
            console.warn('Failed to fetch user info:', userErr)
          }
          
          setStatus('success')
          
          // Redirect to home page after a short delay
          setTimeout(() => {
            router.push('/')
          }, 1500)
        } catch (err: any) {
          setStatus('error')
          setErrorMessage(err.response?.data?.message || 'Failed to complete authentication. Please try again.')
          // Clear token if authentication failed
          localStorage.removeItem('token')
        }
      } else {
        // No token or error - invalid callback
        setStatus('error')
        setErrorMessage('Invalid callback. Please try logging in again.')
      }
    }

    handleCallback()
  }, [searchParams, router])

  return (
    <div className="min-h-screen flex items-center justify-center bg-[#09090b] p-4 relative overflow-hidden">
      {/* Enhanced background effects */}
      <div className="absolute inset-0 overflow-hidden pointer-events-none">
        <div className="absolute top-[-20%] left-[-10%] w-[700px] h-[700px] bg-[#00d9ff]/20 rounded-full blur-[120px] animate-pulse"></div>
        <div className="absolute bottom-[-20%] right-[-10%] w-[700px] h-[700px] bg-[#b026ff]/20 rounded-full blur-[120px] animate-pulse" style={{ animationDelay: '2s' }}></div>
        <div className="absolute top-1/2 left-1/2 transform -translate-x-1/2 -translate-y-1/2 w-[400px] h-[400px] bg-[#00ffff]/10 rounded-full blur-[100px] animate-pulse" style={{ animationDelay: '4s' }}></div>
      </div>

      <motion.div
        initial={{ opacity: 0, scale: 0.95, y: 20 }}
        animate={{ opacity: 1, scale: 1, y: 0 }}
        transition={{ duration: 0.5, ease: 'easeOut' }}
        className="w-full max-w-md relative z-10"
      >
        <Card className="relative overflow-hidden shadow-2xl">
          <CardHeader className="text-center space-y-3 pb-8 pt-10">
            <motion.div
              initial={{ opacity: 0, y: -10 }}
              animate={{ opacity: 1, y: 0 }}
              transition={{ delay: 0.2 }}
            >
              <CardTitle className="text-4xl font-black gradient-text tracking-tight">
                {status === 'loading' && 'Completing Sign In...'}
                {status === 'success' && 'Welcome!'}
                {status === 'error' && 'Authentication Failed'}
              </CardTitle>
            </motion.div>
            <motion.div
              initial={{ opacity: 0 }}
              animate={{ opacity: 1 }}
              transition={{ delay: 0.3 }}
            >
              <CardDescription className="text-base">
                {status === 'loading' && 'Please wait while we complete your authentication'}
                {status === 'success' && 'You have been successfully signed in'}
                {status === 'error' && 'There was a problem signing you in'}
              </CardDescription>
            </motion.div>
          </CardHeader>

          <CardContent className="px-8 pb-10">
            <div className="flex flex-col items-center justify-center space-y-6">
              {/* Status Icon */}
              <motion.div
                initial={{ opacity: 0, scale: 0.5 }}
                animate={{ opacity: 1, scale: 1 }}
                transition={{ delay: 0.4, type: 'spring', stiffness: 200 }}
                className="flex items-center justify-center"
              >
                {status === 'loading' && (
                  <Loader2 className="h-16 w-16 text-[#00d9ff] animate-spin" />
                )}
                {status === 'success' && (
                  <CheckCircle className="h-16 w-16 text-green-500" />
                )}
                {status === 'error' && (
                  <XCircle className="h-16 w-16 text-red-500" />
                )}
              </motion.div>

              {/* Error Message */}
              {status === 'error' && errorMessage && (
                <motion.div
                  initial={{ opacity: 0, y: 10 }}
                  animate={{ opacity: 1, y: 0 }}
                  transition={{ delay: 0.5 }}
                  className="w-full p-4 text-sm text-red-400 bg-red-500/10 border border-red-500/30 rounded-lg backdrop-blur-sm text-center"
                >
                  {errorMessage}
                </motion.div>
              )}

              {/* Success Message */}
              {status === 'success' && (
                <motion.div
                  initial={{ opacity: 0, y: 10 }}
                  animate={{ opacity: 1, y: 0 }}
                  transition={{ delay: 0.5 }}
                  className="w-full p-4 text-sm text-green-400 bg-green-500/10 border border-green-500/30 rounded-lg backdrop-blur-sm text-center"
                >
                  Redirecting you to the platform...
                </motion.div>
              )}

              {/* Action Buttons */}
              {status === 'error' && (
                <motion.div
                  initial={{ opacity: 0, y: 10 }}
                  animate={{ opacity: 1, y: 0 }}
                  transition={{ delay: 0.6 }}
                  className="flex flex-col gap-3 w-full"
                >
                  <Button
                    onClick={() => router.push('/login')}
                    className="w-full h-12 text-base font-bold shadow-lg hover:shadow-xl transition-all duration-200"
                    variant="neon"
                  >
                    Try Again
                  </Button>
                  <Button
                    onClick={() => router.push('/')}
                    variant="outline"
                    className="w-full h-12 bg-transparent hover:bg-white/5 text-white border-white/20 hover:border-white/30 font-medium transition-all"
                  >
                    Go to Home
                  </Button>
                </motion.div>
              )}

              {/* Loading State - Show link to go back */}
              {status === 'loading' && (
                <motion.div
                  initial={{ opacity: 0 }}
                  animate={{ opacity: 1 }}
                  transition={{ delay: 0.6 }}
                  className="text-center"
                >
                  <Link
                    href="/login"
                    className="text-sm text-gray-400 hover:text-[#00d9ff] transition-colors"
                  >
                    Return to login
                  </Link>
                </motion.div>
              )}
            </div>
          </CardContent>
        </Card>
      </motion.div>
    </div>
  )
}


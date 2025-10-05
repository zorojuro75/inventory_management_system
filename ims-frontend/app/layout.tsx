import './globals.css'
import { ThemeProvider } from '../components/theme-provider'

export const metadata = {
  title: 'Inventory Management System',
  description: 'Manage your inventory efficiently',
}

export default function RootLayout({
  children,
}: {
  children: React.ReactNode
}) {
  return (
    <html lang="en">
      <body>
        <ThemeProvider attribute="class" defaultTheme="system" enableSystem>
          {children}
        </ThemeProvider>
      </body>
    </html>
  )
}

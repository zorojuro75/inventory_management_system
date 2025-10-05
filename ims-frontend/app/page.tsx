import Link from 'next/link'

export default function Home() {
  return (
    <main className="flex min-h-screen flex-col items-center justify-center p-4">
      <h1 className="text-4xl font-bold mb-4">Welcome to Inventory Management System</h1>
      <p className="mb-8 text-center max-w-xl">
        Manage your inventory efficiently with real-time updates and detailed analytics.
      </p>
      <div className="flex gap-4">
        <Link
          href="/auth/login"
          className="rounded bg-primary px-6 py-3 text-white hover:bg-primary/90"
        >
          Login
        </Link>
        <Link
          href="/auth/register"
          className="rounded border border-primary px-6 py-3 text-primary hover:bg-primary/10"
        >
          Register
        </Link>
      </div>
    </main>
  )
}

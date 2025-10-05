"use client"

import { useState } from "react"
import { useRouter } from "next/navigation"
import axios from "axios"
import { useForm } from "react-hook-form"
import { zodResolver } from "@hookform/resolvers/zod"
import * as z from "zod"

const registerSchema = z.object({
  email: z.string().email(),
  username: z.string().min(3),
  first_name: z.string().min(1),
  last_name: z.string().min(1),
  password: z.string().min(6),
})

type RegisterFormInputs = z.infer<typeof registerSchema>

export default function RegisterPage() {
  const router = useRouter()
  const [error, setError] = useState<string | null>(null)

  const {
    register,
    handleSubmit,
    formState: { errors },
  } = useForm<RegisterFormInputs>({
    resolver: zodResolver(registerSchema),
  })

  const onSubmit = async (data: RegisterFormInputs) => {
    try {
      const response = await axios.post(
        `${process.env.NEXT_PUBLIC_API_URL}/auth/register`,
        data
      )
      // Save tokens
      localStorage.setItem("access_token", response.data.data.access_token)
      localStorage.setItem("refresh_token", response.data.data.refresh_token)
      router.push("/dashboard")
    } catch (err: any) {
      setError(err.response?.data?.error || "Registration failed")
    }
  }

  return (
    <div className="flex min-h-screen items-center justify-center p-4">
      <form
        onSubmit={handleSubmit(onSubmit)}
        className="w-full max-w-md space-y-6 rounded border p-8 shadow"
      >
        <h2 className="text-2xl font-bold">Register</h2>
        {error && <p className="text-destructive">{error}</p>}
        <div>
          <label htmlFor="email" className="block font-semibold">
            Email
          </label>
          <input
            id="email"
            type="email"
            {...register("email")}
            className="mt-1 w-full rounded border border-input bg-background px-3 py-2"
          />
          {errors.email && (
            <p className="text-destructive">{errors.email.message}</p>
          )}
        </div>
        <div>
          <label htmlFor="username" className="block font-semibold">
            Username
          </label>
          <input
            id="username"
            type="text"
            {...register("username")}
            className="mt-1 w-full rounded border border-input bg-background px-3 py-2"
          />
          {errors.username && (
            <p className="text-destructive">{errors.username.message}</p>
          )}
        </div>
        <div className="flex gap-2">
          <div className="flex-1">
            <label htmlFor="first_name" className="block font-semibold">
              First Name
            </label>
            <input
              id="first_name"
              type="text"
              {...register("first_name")}
              className="mt-1 w-full rounded border border-input bg-background px-3 py-2"
            />
            {errors.first_name && (
              <p className="text-destructive">{errors.first_name.message}</p>
            )}
          </div>
          <div className="flex-1">
            <label htmlFor="last_name" className="block font-semibold">
              Last Name
            </label>
            <input
              id="last_name"
              type="text"
              {...register("last_name")}
              className="mt-1 w-full rounded border border-input bg-background px-3 py-2"
            />
            {errors.last_name && (
              <p className="text-destructive">{errors.last_name.message}</p>
            )}
          </div>
        </div>
        <div>
          <label htmlFor="password" className="block font-semibold">
            Password
          </label>
          <input
            id="password"
            type="password"
            {...register("password")}
            className="mt-1 w-full rounded border border-input bg-background px-3 py-2"
          />
          {errors.password && (
            <p className="text-destructive">{errors.password.message}</p>
          )}
        </div>
        <button
          type="submit"
          className="w-full rounded bg-primary px-4 py-2 text-white hover:bg-primary/90"
        >
          Register
        </button>
      </form>
    </div>
  )
}

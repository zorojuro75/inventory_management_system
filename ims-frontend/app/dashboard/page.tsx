"use client"

import { useEffect, useState } from "react"
import { useRouter } from "next/navigation"
import axios from "axios"
import Link from "next/link"

interface InventoryItem {
  id: number
  sku: string
  name: string
  quantity: number
  unit_price: number
  low_stock: boolean
}

interface Notification {
  id: number
  title: string
  message: string
  type: string
  is_read: boolean
}

export default function DashboardPage() {
  const router = useRouter()
  const [items, setItems] = useState<InventoryItem[]>([])
  const [notifications, setNotifications] = useState<Notification[]>([])
  const [stats, setStats] = useState({
    totalItems: 0,
    lowStockItems: 0,
    totalValue: 0,
  })

  useEffect(() => {
    const token = localStorage.getItem("access_token")
    if (!token) {
      router.push("/auth/login")
      return
    }

    // Fetch inventory items
    axios
      .get(`${process.env.NEXT_PUBLIC_API_URL}/inventory?limit=5`, {
        headers: { Authorization: `Bearer ${token}` },
      })
      .then((response) => {
        setItems(response.data.data.items)
        setStats({
          totalItems: response.data.data.pagination.total,
          lowStockItems: response.data.data.items.filter((item: InventoryItem) => item.low_stock).length,
          totalValue: response.data.data.items.reduce((sum: number, item: InventoryItem) => sum + item.unit_price * item.quantity, 0),
        })
      })
      .catch(() => {
        // Handle error
      })

    // Fetch notifications
    axios
      .get(`${process.env.NEXT_PUBLIC_API_URL}/notifications?limit=5`, {
        headers: { Authorization: `Bearer ${token}` },
      })
      .then((response) => {
        setNotifications(response.data.data.notifications)
      })
      .catch(() => {
        // Handle error
      })
  }, [router])

  return (
    <div className="container mx-auto p-6">
      <h1 className="text-3xl font-bold mb-6">Dashboard</h1>

      {/* Stats Cards */}
      <div className="grid grid-cols-1 md:grid-cols-3 gap-6 mb-8">
        <div className="rounded border p-6">
          <h3 className="text-lg font-semibold">Total Items</h3>
          <p className="text-2xl font-bold">{stats.totalItems}</p>
        </div>
        <div className="rounded border p-6">
          <h3 className="text-lg font-semibold">Low Stock Items</h3>
          <p className="text-2xl font-bold text-destructive">{stats.lowStockItems}</p>
        </div>
        <div className="rounded border p-6">
          <h3 className="text-lg font-semibold">Total Value</h3>
          <p className="text-2xl font-bold">${stats.totalValue.toFixed(2)}</p>
        </div>
      </div>

      <div className="grid grid-cols-1 lg:grid-cols-2 gap-6">
        {/* Recent Items */}
        <div className="rounded border p-6">
          <h2 className="text-xl font-semibold mb-4">Recent Items</h2>
          <div className="space-y-2">
            {items.map((item) => (
              <div key={item.id} className="flex justify-between items-center p-2 border rounded">
                <div>
                  <p className="font-medium">{item.name}</p>
                  <p className="text-sm text-muted-foreground">SKU: {item.sku}</p>
                </div>
                <div className="text-right">
                  <p className="font-medium">Qty: {item.quantity}</p>
                  {item.low_stock && (
                    <p className="text-sm text-destructive">Low Stock</p>
                  )}
                </div>
              </div>
            ))}
          </div>
          <Link
            href="/inventory"
            className="mt-4 inline-block text-primary hover:underline"
          >
            View All Items →
          </Link>
        </div>

        {/* Recent Notifications */}
        <div className="rounded border p-6">
          <h2 className="text-xl font-semibold mb-4">Recent Notifications</h2>
          <div className="space-y-2">
            {notifications.map((notification) => (
              <div key={notification.id} className="p-2 border rounded">
                <p className="font-medium">{notification.title}</p>
                <p className="text-sm text-muted-foreground">{notification.message}</p>
                <p className="text-xs text-muted-foreground">
                  {notification.is_read ? "Read" : "Unread"}
                </p>
              </div>
            ))}
          </div>
        </div>
      </div>
    </div>
  )
}

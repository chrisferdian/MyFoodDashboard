"use client"

import { useEffect, useState } from "react"
import api from "@/lib/api"

type Book = {
  id: number
  title: string
  author: string
  year: number
}

export default function Home() {
  const [books, setBooks] = useState<Book[]>([])
  const [title, setTitle] = useState("")
  const [author, setAuthor] = useState("")
  const [year, setYear] = useState<number | "">("")
  const [editingId, setEditingId] = useState<number | null>(null)
  const [loading, setLoading] = useState(false)
  const [error, setError] = useState<string | null>(null)

  const fetchBooks = async () => {
    setLoading(true)
    try {
      const res = await api.get<Book[]>("/books")
      setBooks(res.data || [])
      setError(null)
    } catch (err) {
      setError("Failed to fetch books.")
    } finally {
      setLoading(false)
    }
  }

  const addOrUpdateBook = async () => {
    if (!title || !author || !year) return
    setLoading(true)
    try {
      if (editingId) {
        await api.put(`/books/${editingId}`, { title, author, year: Number(year) })
        setEditingId(null)
      } else {
        await api.post("/books", { title, author, year: Number(year) })
      }
      setTitle("")
      setAuthor("")
      setYear("")
      setError(null)
      fetchBooks()
    } catch (err) {
      setError("Failed to save book.")
    } finally {
      setLoading(false)
    }
  }

  const deleteBook = async (id: number) => {
    setLoading(true)
    try {
      await api.delete(`/books/${id}`)
      setError(null)
      fetchBooks()
    } catch (err) {
      setError("Failed to delete book.")
    } finally {
      setLoading(false)
    }
  }

  const startEdit = (book: Book) => {
    setEditingId(book.id)
    setTitle(book.title)
    setAuthor(book.author)
    setYear(book.year)
  }

  useEffect(() => {
    fetchBooks()
  }, [])

  return (
    <div className="min-h-screen bg-gradient-to-br from-gray-50 via-white to-gray-100 px-4 py-10 flex flex-col items-center">
      <div className="max-w-xl w-full">
        <h1 className="text-3xl font-semibold text-gray-900 mb-8 text-center tracking-tight">
          📚 Book List
        </h1>

        <form
          className="bg-white/80 backdrop-blur rounded-2xl shadow-lg p-6 mb-8 flex flex-col gap-4 border border-gray-100"
          onSubmit={e => {
            e.preventDefault()
            addOrUpdateBook()
          }}
        >
          <div className="flex flex-col md:flex-row gap-4">
            <input
              placeholder="Title"
              value={title}
              onChange={e => setTitle(e.target.value)}
              className="border border-gray-300 rounded-xl px-4 py-2 text-gray-800 focus:outline-none focus:ring-2 focus:ring-blue-200 transition w-full"
              required
            />
            <input
              placeholder="Author"
              value={author}
              onChange={e => setAuthor(e.target.value)}
              className="border border-gray-300 rounded-xl px-4 py-2 text-gray-800 focus:outline-none focus:ring-2 focus:ring-blue-200 transition w-full"
              required
            />
            <input
              placeholder="Year"
              type="number"
              value={year}
              onChange={e => setYear(e.target.value ? Number(e.target.value) : "")}
              className="border border-gray-300 rounded-xl px-4 py-2 text-gray-800 focus:outline-none focus:ring-2 focus:ring-blue-200 transition w-24"
              required
            />
          </div>
          <div className="flex gap-3">
            <button
              type="submit"
              className="bg-gradient-to-r from-blue-500 to-blue-400 text-white px-5 py-2 rounded-xl shadow hover:from-blue-600 hover:to-blue-500 transition font-medium"
              disabled={loading}
            >
              {editingId ? "Update Book" : "Add Book"}
            </button>
            {editingId && (
              <button
                type="button"
                className="bg-gray-200 text-gray-700 px-5 py-2 rounded-xl hover:bg-gray-300 transition font-medium"
                onClick={() => {
                  setEditingId(null)
                  setTitle("")
                  setAuthor("")
                  setYear("")
                }}
                disabled={loading}
              >
                Cancel
              </button>
            )}
          </div>
        </form>

        {error && <div className="mb-4 text-red-500 text-center">{error}</div>}

        {loading ? (
          <div className="text-center py-8 text-lg text-gray-400">Loading…</div>
        ) : (
          <ul className="space-y-4">
            {books.map(book => (
              <li
                key={book.id}
                className="bg-white/90 rounded-2xl shadow-md p-5 flex flex-col md:flex-row md:items-center justify-between border border-gray-100 hover:shadow-lg transition"
              >
                <div className="flex-1">
                  <div className="font-semibold text-xl text-gray-900">{book.title}</div>
                  <div className="text-gray-600">{book.author}</div>
                  <div className="text-sm text-gray-400">{book.year}</div>
                </div>
                <div className="flex gap-2 mt-4 md:mt-0">
                  <button
                    className="bg-gradient-to-r from-yellow-400 to-yellow-300 text-white px-4 py-1 rounded-xl shadow hover:from-yellow-500 hover:to-yellow-400 transition"
                    onClick={() => startEdit(book)}
                    disabled={loading}
                    aria-label={`Edit ${book.title}`}
                  >
                    ✏️ Edit
                  </button>
                  <button
                    className="bg-gradient-to-r from-red-500 to-red-400 text-white px-4 py-1 rounded-xl shadow hover:from-red-600 hover:to-red-500 transition"
                    onClick={() => deleteBook(book.id)}
                    disabled={loading}
                    aria-label={`Delete ${book.title}`}
                  >
                    🗑 Delete
                  </button>
                </div>
              </li>
            ))}
          </ul>
        )}
      </div>
    </div>
  )
}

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

  const fetchBooks = async () => {
    const res = await api.get<Book[]>("/books")
    setBooks(res.data || [])
  }

  const addOrUpdateBook = async () => {
    if (!title || !author || !year) return
    if (editingId) {
      await api.put(`/books/${editingId}`, { title, author, year: Number(year) })
      setEditingId(null)
    } else {
      await api.post("/books", { title, author, year: Number(year) })
    }
    setTitle("")
    setAuthor("")
    setYear("")
    fetchBooks()
  }
  
  const deleteBook = async (id: number) => {
    await api.delete(`/books/${id}`)
    fetchBooks()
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
    <div style={{ padding: "20px", maxWidth: "600px", margin: "auto" }}>
      <h1>📚 Book List</h1>

      <div style={{ marginBottom: "20px" }}>
        <input
          placeholder="Title"
          value={title}
          onChange={(e) => setTitle(e.target.value)}
          style={{ marginRight: "10px" }}
        />
        <input
          placeholder="Author"
          value={author}
          onChange={(e) => setAuthor(e.target.value)}
          style={{ marginRight: "10px" }}
        />
        <input
          placeholder="Year"
          type="number"
          value={year}
          onChange={(e) =>
            setYear(e.target.value ? Number(e.target.value) : "")
          }
          style={{ marginRight: "10px", width: "80px" }}
        />
        <button onClick={addOrUpdateBook}>
          {editingId ? "Update Book" : "Add Book"}
        </button>
        {editingId && (
          <button
            style={{ marginLeft: "10px" }}
            onClick={() => {
              setEditingId(null)
              setTitle("")
              setAuthor("")
              setYear("")
            }}
          >
            Cancel
          </button>
        )}
      </div>

      <ul>
        {books.map((book) => (
          <li key={book.id} style={{ marginBottom: "8px" }}>
            <strong>{book.title}</strong> — {book.author} ({book.year})
            <button
              style={{ marginLeft: "10px" }}
              onClick={() => startEdit(book)}
            >
              ✏️ Edit
            </button>
            <button
              style={{ marginLeft: "5px", color: "red" }}
              onClick={() => deleteBook(book.id)}
            >
              🗑 Delete
            </button>
          </li>
        ))}
      </ul>
    </div>
  )
}

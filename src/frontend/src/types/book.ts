// src/frontend/src/types/book.ts

// Tipe data mentah sesuai respon JSON dari Backend (snake_case)
export interface BookApi {
  id: string;
  title: string;
  text_file: string;
  cover_file: string;
}

// Tipe data yang digunakan di dalam komponen React (camelCase)
export interface Book {
  id: string;
  title: string;
  textFile: string;
  coverFile: string;
  similarity?: number; // Opsional, hanya ada saat search/recommendation
}

export interface PaginatedBooksResponse {
  data: Book[];
  page: number;
  limit: number;
  total: number;
  totalPages: number;
}
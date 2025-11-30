// src/frontend/src/services/searchService.ts

import { mapBook } from "./bookService";
import type { BookApi } from "../types/book";

// Hapus trailing slash jika ada
const API_BASE_URL = (import.meta.env.VITE_API_URL ?? "http://localhost:8080/api").replace(/\/$/, "");

// Struktur item hasil search dari backend
interface SearchResultItemApi {
  book: BookApi;
  similarity: number;
}

interface SearchResponse {
  data: SearchResultItemApi[] | null; // Bisa null jika backend error
}

// Tipe untuk UI
export interface SearchResultItem {
  book: ReturnType<typeof mapBook>;
  similarity: number;
}

const handleSearchResponse = async (response: Response): Promise<SearchResultItem[]> => {
  if (!response.ok) {
    const text = await response.text();
    // Parse error JSON if possible
    try {
        const json = JSON.parse(text);
        throw new Error(json.error || "Search failed");
    } catch {
        throw new Error(text || "Search failed");
    }
  }
  const json: SearchResponse = await response.json();
  
  const data = json.data || [];

  return data.map((item) => ({
    book: mapBook(item.book, item.similarity),
    similarity: item.similarity
  }));
};

export async function searchBooksByText(query: string, k: number = 10): Promise<SearchResultItem[]> {
  const response = await fetch(`${API_BASE_URL}/search/text`, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ query, k }),
  });
  return handleSearchResponse(response);
}

export async function searchBooksByImage(file: File, k: number = 10): Promise<SearchResultItem[]> {
  const formData = new FormData();
  formData.append("image", file);
  formData.append("k", k.toString());

  const response = await fetch(`${API_BASE_URL}/search/image`, {
    method: "POST",
    body: formData,
  });
  return handleSearchResponse(response);
}

export async function getRecommendations(bookId: string, k: number = 5): Promise<SearchResultItem[]> {
  const response = await fetch(`${API_BASE_URL}/books/${bookId}/recommendations?k=${k}`);
  return handleSearchResponse(response);
}
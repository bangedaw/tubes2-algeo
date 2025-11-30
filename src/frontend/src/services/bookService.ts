import type { Book, BookApi, PaginatedBooksResponse } from "../types/book";

const API_BASE_URL = (import.meta.env.VITE_API_URL ?? "http://localhost:8080/api").replace(/\/$/, "");

export const ASSET_BASE_URL = API_BASE_URL.replace(/\/api$/, "");

type PaginatedApiIdsResponse = {
  data: BookApi[];
  page: number;
  limit: number;
  total: number;
  totalPages: number;
};

// Mapper: Mengubah format Backend (snake_case) ke Frontend (camelCase)
export const mapBook = (payload: BookApi, similarity?: number): Book => ({
  id: payload.id,
  title: payload.title,
  textFile: payload.text_file,
  coverFile: `${ASSET_BASE_URL}/${payload.cover_file}`,
  similarity: similarity ?? 0,
});

// Helper untuk parse JSON dengan aman
const handleResponse = async <T>(response: Response): Promise<T> => {
  const text = await response.text();
  if (!response.ok) {
    let errorMsg = response.statusText;
    try {
        const json = JSON.parse(text);
        errorMsg = json.error || errorMsg;
    } catch {
        // ignore json parse error
    }
    throw new Error(errorMsg || "API Request Failed");
  }
  return JSON.parse(text);
};

export async function getBooks(
  page: number,
  limit: number
): Promise<PaginatedBooksResponse> {
  const params = new URLSearchParams({
    page: String(page),
    limit: String(limit),
  });
  const response = await fetch(`${API_BASE_URL}/books?${params.toString()}`);
  const payload = await handleResponse<PaginatedApiIdsResponse>(response);

  return {
    data: payload.data.map((b) => mapBook(b)),
    page: payload.page,
    limit: payload.limit,
    total: payload.total,
    totalPages: payload.totalPages,
  };
}

export async function getBookById(id: string): Promise<Book> {
  const response = await fetch(`${API_BASE_URL}/books/${id}`);
  const payload = await handleResponse<BookApi>(response);
  return mapBook(payload);
}
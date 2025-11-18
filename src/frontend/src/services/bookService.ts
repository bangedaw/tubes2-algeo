import type { Book, PaginatedBooksResponse } from "../types/book";

const API_BASE_URL = (import.meta.env.VITE_API_URL ?? "/api").replace(/\/$/, "");

type BookApi = {
  id: string;
  title: string;
  text_file: string;
  cover_file: string;
};

type PaginatedBooksApiResponse = {
  data: BookApi[];
  page: number;
  limit: number;
  total: number;
  totalPages: number;
};

const computeSimilarity = (id: string): number => {
  // TODO: Implement Similarity Algorithm
  // Untuk sementara, pakai metode randomize with hash
  const hash = Array.from(id).reduce((acc, char) => acc + char.charCodeAt(0), 0);
  return Math.min(100, 70 + (hash % 31));
};

const mapBook = (payload: BookApi): Book => ({
  id: payload.id,
  title: payload.title,
  textFile: payload.text_file,
  coverFile: payload.cover_file,
  similarity: computeSimilarity(payload.id),
});

const parseJson = <T>(raw: string): T => {
  const trimmed = raw.trim();
  if (!trimmed) {
    throw new Error("Server returned an empty response.");
  }

  // Remove potential BOM characters before parsing.
  const normalized = trimmed.replace(/^\uFEFF/, "");

  try {
    return JSON.parse(normalized) as T;
  } catch (error) {
    if (normalized.startsWith("<")) {
      throw new Error("Server returned HTML instead of JSON. Please check the API endpoint.");
    }
    throw new Error(
      `Server returned invalid JSON. Please try again. (details: ${(error as Error).message})`,
    );
  }
};

const handleResponse = async <T>(response: Response): Promise<T> => {
  const raw = await response.text();

  if (response.ok) {
    return parseJson<T>(raw);
  }

  const defaultMessage = `Request failed with status ${response.status}`;
  if (!raw) {
    throw new Error(defaultMessage);
  }

  try {
    const parsed = parseJson<{ error?: string }>(raw);
    if (parsed.error) {
      throw new Error(parsed.error);
    }
  } catch (error) {
    throw new Error(
      error instanceof Error
        ? error.message
        : `Request failed with status ${response.status}`,
    );
  }

  throw new Error(defaultMessage);
};

export async function getBooks(
  page: number,
  limit: number,
): Promise<PaginatedBooksResponse> {
  const params = new URLSearchParams({
    page: String(page),
    limit: String(limit),
  });
  const response = await fetch(`${API_BASE_URL}/books?${params.toString()}`);
  const payload = await handleResponse<PaginatedBooksApiResponse>(response);
  const mapped = payload.data.map(mapBook).sort((a, b) => b.similarity - a.similarity);

  return {
    data: mapped,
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

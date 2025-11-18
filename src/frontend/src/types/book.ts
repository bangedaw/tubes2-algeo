export interface Book {
  id: string;
  title: string;
  textFile: string;
  coverFile: string;
  similarity: number;
}

export interface PaginatedBooksResponse {
  data: Book[];
  page: number;
  limit: number;
  total: number;
  totalPages: number;
}

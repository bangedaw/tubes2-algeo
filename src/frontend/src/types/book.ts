export interface BookApi {
  id: string;
  title: string;
  text_file: string;
  cover_file: string;
  content?: string;
}

export interface Book {
  id: string;
  title: string;
  textFile: string;
  coverFile: string;
  content?: string;
  similarity?: number; 
}

export interface PaginatedBooksResponse {
  data: Book[];
  page: number;
  limit: number;
  total: number;
  totalPages: number;
}
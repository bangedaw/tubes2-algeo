import { useEffect, useRef, useState } from "react";
import { Search, ChevronLeft, ChevronRight, Paperclip, X, AlertCircle } from "lucide-react";
import { useNavigate } from "react-router-dom";
import { Button } from "./ui/button";
import {
  Dialog,
  DialogContent,
  DialogHeader,
  DialogTitle,
  DialogTrigger,
  DialogDescription,
} from "./ui/dialog";
import { ImageWithFallback } from "../figma/ImageWithFallback";
import { getBooks } from "../services/bookService";
import {
  searchBooksByText,
  searchBooksByImage,
  type SearchResultItem,
} from "../services/searchService";
import type { Book } from "../types/book";

const BOOKS_PER_PAGE = 8;

export function HomePage() {
  const navigate = useNavigate();
  const fileInputRef = useRef<HTMLInputElement | null>(null);

  // --- State ---
  const [query, setQuery] = useState("");
  const [isSearching, setIsSearching] = useState(false);
  const [searchResults, setSearchResults] = useState<SearchResultItem[] | null>(null);

  const [currentPage, setCurrentPage] = useState(1);
  const [books, setBooks] = useState<Book[]>([]);
  const [totalBooks, setTotalBooks] = useState(0);
  const [totalPages, setTotalPages] = useState(1);
  const [isLoading, setIsLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);

  // --- Upload State ---
  const [uploadDialogOpen, setUploadDialogOpen] = useState(false);
  const [uploadFile, setUploadFile] = useState<File | null>(null);
  const [previewUrl, setPreviewUrl] = useState<string | null>(null);

  // --- Helpers for Display ---
  const displayStart = totalBooks === 0 ? 0 : (currentPage - 1) * BOOKS_PER_PAGE + 1;
  const displayEnd = Math.min(currentPage * BOOKS_PER_PAGE, totalBooks);

  // --- 1. Fetch Default Books (Pagination) ---
  useEffect(() => {
    if (isSearching) return;

    let isMounted = true;
    setIsLoading(true);
    getBooks(currentPage, BOOKS_PER_PAGE)
      .then((res) => {
        if (isMounted) {
          setBooks(res.data);
          setTotalBooks(res.total);
          setTotalPages(res.totalPages);
        }
      })
      .catch((err) => isMounted && setError(err.message))
      .finally(() => isMounted && setIsLoading(false));

    return () => {
      isMounted = false;
    };
  }, [currentPage, isSearching]);

  // --- 2. Handle Text Search ---
  const handleSearch = async (e?: React.FormEvent) => {
    e?.preventDefault();
    if (!query.trim()) {
      setIsSearching(false);
      setSearchResults(null);
      return;
    }

    setIsSearching(true);
    setIsLoading(true);
    setError(null);

    try {
      const results = await searchBooksByText(query);
      setSearchResults(results);
    } catch (err) {
      const msg = err instanceof Error ? err.message : "Failed to perform search.";
      setError(msg);
    } finally {
      setIsLoading(false);
    }
  };

  // --- 3. Handle Image Search ---
  const handleImageSearch = async () => {
    if (!uploadFile) return;

    setIsSearching(true);
    setIsLoading(true);
    setUploadDialogOpen(false);
    setError(null);

    try {
      const results = await searchBooksByImage(uploadFile);
      setSearchResults(results);
    } catch (err) {
      const msg = err instanceof Error ? err.message : "Image search failed.";
      setError(msg);
    } finally {
      setIsLoading(false);
    }
  };

  const handleFileSelect = (e: React.ChangeEvent<HTMLInputElement>) => {
    if (e.target.files?.[0]) {
      const file = e.target.files[0];
      setUploadFile(file);
      setPreviewUrl(URL.createObjectURL(file));
    }
  };

  const clearSearch = () => {
    setQuery("");
    setSearchResults(null);
    setIsSearching(false);
    setCurrentPage(1);
    setUploadFile(null);
    setPreviewUrl(null);
  };

  // Determine what to display
  const displayBooks = isSearching
    ? searchResults?.map((r) => ({ ...r.book, similarity: r.similarity })) ?? []
    : books;

  return (
    <div className="min-h-screen text-white pb-20">
      {/* Header & Search Bar */}
      <section className="pt-32 pb-10 px-6 text-center">
        <h1 className="text-5xl font-bold mb-6">Eigen Pustaka</h1>

        <div className="max-w-3xl mx-auto glass-panel rounded-full p-2 flex items-center gap-3 px-4">
          <Search className="w-5 h-5 text-white/40" />
          <form onSubmit={handleSearch} className="flex-1">
            <input
              type="text"
              value={query}
              onChange={(e) => setQuery(e.target.value)}
              placeholder="Search query..."
              className="w-full bg-transparent outline-none text-white h-10"
            />
          </form>
          {isSearching && (
            <button onClick={clearSearch} className="p-2 hover:text-red-500">
              <X className="w-4 h-4" />
            </button>
          )}

          {/* Image Upload Trigger */}
          <Dialog open={uploadDialogOpen} onOpenChange={setUploadDialogOpen}>
            <DialogTrigger asChild>
              <button className="p-2 hover:text-[#ff4500]">
                <Paperclip className="w-5 h-5" />
              </button>
            </DialogTrigger>
            <DialogContent className="bg-[#0f0f0f] border-white/10 text-white">
              <DialogHeader>
                <DialogTitle>Visual Search</DialogTitle>
                <DialogDescription>
                  Upload cover to find similar books.
                </DialogDescription>
              </DialogHeader>
              <div className="mt-4 space-y-4">
                {previewUrl ? (
                  <div className="relative">
                    <img
                      src={previewUrl}
                      className="h-48 mx-auto rounded-lg object-contain"
                      alt="preview"
                    />
                    <button
                      onClick={() => {
                        setUploadFile(null);
                        setPreviewUrl(null);
                      }}
                      className="absolute top-0 right-0 bg-black p-1 rounded-full"
                    >
                      <X className="w-4 h-4" />
                    </button>
                  </div>
                ) : (
                  <div
                    onClick={() => fileInputRef.current?.click()}
                    className="border-2 border-dashed border-white/20 h-32 flex items-center justify-center cursor-pointer hover:bg-white/5 rounded-lg"
                  >
                    <span className="text-sm text-white/50">
                      Click to upload image
                    </span>
                  </div>
                )}
                <input
                  ref={fileInputRef}
                  type="file"
                  className="hidden"
                  accept="image/*"
                  onChange={handleFileSelect}
                />
                <Button
                  onClick={handleImageSearch}
                  disabled={!uploadFile}
                  className="w-full blood-button"
                >
                  Search
                </Button>
              </div>
            </DialogContent>
          </Dialog>
        </div>
      </section>

      {/* Results Grid */}
      <main className="max-w-7xl mx-auto px-6">
        {/* Statistics / Count Display */}
        {!isSearching && totalBooks > 0 && (
          <div className="flex justify-end mb-4">
            <span className="text-sm text-[#ff4500] font-mono">
              {displayStart}-{displayEnd} of {totalBooks}
            </span>
          </div>
        )}

        {error && (
          <div className="p-4 bg-red-500/20 text-red-200 rounded mb-8 flex items-center gap-2">
            <AlertCircle className="w-5 h-5" />
            {error}
          </div>
        )}

        {isLoading ? (
          <div className="text-center py-20">
            Processing matrix operations...
          </div>
        ) : (
          <>
            <div className="grid grid-cols-2 md:grid-cols-4 gap-6">
              {displayBooks.map((book) => (
                <div
                  key={book.id}
                  onClick={() => navigate(`/book/${book.id}`)}
                  className="group cursor-pointer"
                >
                  <div className="aspect-[2/3] rounded-lg overflow-hidden bg-white/5 relative">
                    <ImageWithFallback
                      src={`http://localhost:8080/covers/${book.coverFile}`}
                      className="w-full h-full object-cover transition-transform group-hover:scale-110"
                    />
                    {/* Menggunakan Nullish Coalescing (?? 0) untuk menghindari error undefined */}
                    {(book.similarity ?? 0) > 0 && (
                      <div className="absolute top-2 right-2 bg-black/80 text-[#ff4500] text-xs font-bold px-2 py-1 rounded">
                        {(book.similarity ?? 0).toFixed(1)}%
                      </div>
                    )}
                  </div>
                  <h3 className="mt-3 font-medium truncate group-hover:text-[#ff4500]">
                    {book.title}
                  </h3>
                </div>
              ))}
            </div>

            {/* Pagination (Only show when NOT searching) */}
            {!isSearching && (
              <div className="flex justify-center gap-4 mt-10">
                <Button
                  variant="outline"
                  disabled={currentPage === 1}
                  onClick={() => setCurrentPage((p) => Math.max(1, p - 1))}
                >
                  <ChevronLeft className="w-4 h-4" />
                </Button>
                <span className="py-2 text-white/50">
                  Page {currentPage} of {totalPages}
                </span>
                <Button
                  variant="outline"
                  disabled={currentPage === totalPages}
                  onClick={() =>
                    setCurrentPage((p) => Math.min(totalPages, p + 1))
                  }
                >
                  <ChevronRight className="w-4 h-4" />
                </Button>
              </div>
            )}
          </>
        )}
      </main>
    </div>
  );
}
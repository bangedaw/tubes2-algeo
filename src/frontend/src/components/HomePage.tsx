import { useEffect, useRef, useState } from "react";
import {
  Search,
  ChevronLeft,
  ChevronRight,
  Paperclip,
  X,
  AlertCircle,
  FileText,
  Image as ImageIcon,
} from "lucide-react";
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
  const [searchResults, setSearchResults] = useState<SearchResultItem[] | null>(
    null
  );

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
  const [uploadMode, setUploadMode] = useState<"image" | "text">("image"); // Untuk membedakan mode upload

  // --- Helpers for Display ---
  const displayStart =
    totalBooks === 0 ? 0 : (currentPage - 1) * BOOKS_PER_PAGE + 1;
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

  // --- 2. Handle Text Search (LSA) ---
  const handleSearch = async (e?: React.FormEvent) => {
    e?.preventDefault();
    if (!query.trim()) {
      clearSearch();
      return;
    }

    setIsSearching(true);
    setIsLoading(true);
    setError(null);

    try {
      // Menggunakan query string dari input atau hasil bacaan file txt
      const results = await searchBooksByText(query);
      setSearchResults(results);
    } catch (err) {
      const msg =
        err instanceof Error ? err.message : "Failed to perform search.";
      setError(msg);
    } finally {
      setIsLoading(false);
    }
  };

  // --- 3. Handle File Upload (Image PCA / Text LSA) ---
  const handleFileUpload = async (e: React.ChangeEvent<HTMLInputElement>) => {
    const file = e.target.files?.[0];
    if (!file) return;

    setError(null);

    // Case 1: Image Upload (PCA Search)
    if (file.type.startsWith("image/")) {
      setUploadMode("image");
      setUploadFile(file);
      setPreviewUrl(URL.createObjectURL(file));
    }
    // Case 2: Text Upload (LSA Search - Bonus Feature)
    else if (file.type === "text/plain") {
      setUploadMode("text");
      setUploadFile(file);
      // Baca isi file teks untuk preview atau langsung search
      try {
        const text = await file.text();
        setQuery(text); // Masukkan ke search bar agar user tahu isinya
        setPreviewUrl(null); // Tidak ada preview gambar
        // eslint-disable-next-line @typescript-eslint/no-unused-vars
      } catch (err) {
        setError("Failed to read text file.");
      }
    } else {
      setError("Unsupported file type. Please upload an Image or .txt file.");
    }
  };

  const executeUploadSearch = async () => {
    if (!uploadFile) return;
    setUploadDialogOpen(false);
    setIsSearching(true);
    setIsLoading(true);

    try {
      if (uploadMode === "image") {
        const results = await searchBooksByImage(uploadFile);
        setSearchResults(results);
      } else {
        // Jika mode text, kita sudah setQuery di handleFileUpload
        // Tinggal panggil fungsi search text biasa
        await handleSearch();
      }
    } catch (err) {
      const msg = err instanceof Error ? err.message : "Search failed.";
      setError(msg);
    } finally {
      setIsLoading(false);
    }
  };

  const clearSearch = () => {
    setQuery("");
    setSearchResults(null);
    setIsSearching(false);
    setCurrentPage(1);
    setUploadFile(null);
    setPreviewUrl(null);
    setError(null);
  };

  // Determine what to display
  const displayBooks = isSearching
    ? searchResults?.map((r) => ({ ...r.book, similarity: r.similarity })) ?? []
    : books;

  return (
    <div className="min-h-screen text-white pb-20">
      {/* Header & Search Bar */}
      <section className="pt-32 pb-10 px-6 text-center">
        <h1 className="text-5xl font-bold mb-6 font-serif">LunarShelf</h1>

        <div className="max-w-3xl mx-auto glass-panel rounded-full p-2 flex items-center gap-3 px-4">
          <Search className="w-5 h-5 text-white/40" />
          <form onSubmit={handleSearch} className="flex-1">
            <input
              type="text"
              value={query}
              onChange={(e) => setQuery(e.target.value)}
              placeholder="Search by title, content, or upload a .txt file..."
              className="w-full bg-transparent outline-none text-white h-10 placeholder:text-white/30"
            />
          </form>
          {isSearching && (
            <button
              onClick={clearSearch}
              className="p-2 hover:text-red-500 transition-colors"
            >
              <X className="w-4 h-4" />
            </button>
          )}

          {/* Upload Dialog */}
          <Dialog open={uploadDialogOpen} onOpenChange={setUploadDialogOpen}>
            <DialogTrigger asChild>
              <button
                className="p-2 hover:text-primary transition-colors"
                title="Upload Image or Text"
              >
                <Paperclip className="w-5 h-5" />
              </button>
            </DialogTrigger>
            <DialogContent className="bg-[#0f0f0f] border-white/10 text-white sm:max-w-md">
              <DialogHeader>
                <DialogTitle>Smart Search</DialogTitle>
                <DialogDescription>
                  Upload an image for Visual Search (PCA) or a text file for
                  Semantic Search (LSA).
                </DialogDescription>
              </DialogHeader>

              <div className="mt-4 space-y-4">
                <div
                  onClick={() => fileInputRef.current?.click()}
                  className="border-2 border-dashed border-white/20 h-40 flex flex-col items-center justify-center cursor-pointer hover:bg-white/5 rounded-xl transition-colors group"
                >
                  {uploadFile ? (
                    uploadMode === "image" && previewUrl ? (
                      <img
                        src={previewUrl}
                        className="h-full w-full object-contain rounded-lg p-2"
                        alt="preview"
                      />
                    ) : (
                      <div className="flex flex-col items-center text-primary">
                        <FileText className="w-10 h-10 mb-2" />
                        <span className="text-sm font-medium">
                          {uploadFile.name}
                        </span>
                        <span className="text-xs text-white/50">
                          Text file loaded
                        </span>
                      </div>
                    )
                  ) : (
                    <>
                      <div className="flex gap-4 mb-2 text-white/40 group-hover:text-white/70 transition-colors">
                        <ImageIcon className="w-8 h-8" />
                        <FileText className="w-8 h-8" />
                      </div>
                      <span className="text-sm text-white/50">
                        Click to upload Image or .txt
                      </span>
                    </>
                  )}
                </div>

                <input
                  ref={fileInputRef}
                  type="file"
                  className="hidden"
                  accept="image/*,.txt"
                  onChange={handleFileUpload}
                />

                {uploadFile && (
                  <div className="flex justify-between items-center bg-white/5 px-4 py-2 rounded">
                    <span className="text-sm truncate max-w-[200px]">
                      {uploadFile.name}
                    </span>
                    <button
                      onClick={(e) => {
                        e.stopPropagation();
                        setUploadFile(null);
                        setPreviewUrl(null);
                        setQuery("");
                      }}
                      className="text-white/50 hover:text-red-400"
                    >
                      <X className="w-4 h-4" />
                    </button>
                  </div>
                )}

                <Button
                  onClick={executeUploadSearch}
                  disabled={!uploadFile}
                  className="w-full blood-button"
                >
                  Search Artifacts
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
              {displayStart}-{displayEnd} of {totalBooks} artifacts
            </span>
          </div>
        )}

        {error && (
          <div className="p-4 bg-red-500/10 border border-red-500/20 text-red-200 rounded-lg mb-8 flex items-center gap-2">
            <AlertCircle className="w-5 h-5" />
            {error}
          </div>
        )}

        {isLoading ? (
          <div className="flex flex-col items-center justify-center py-20 gap-4">
            <div className="w-8 h-8 border-2 border-[#ff4500] border-t-transparent rounded-full animate-spin"></div>
            <span className="text-white/50">
              Processing matrix operations...
            </span>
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
                  <div className="aspect-[2/3] rounded-lg overflow-hidden bg-white/5 relative shadow-lg">
                    {/* Menggunakan book.coverFile yang sudah URL absolut dari service */}
                    <ImageWithFallback
                      src={book.coverFile}
                      alt={book.title}
                      className="w-full h-full object-cover transition-transform duration-500 group-hover:scale-110"
                    />

                    {/* Badge Similarity */}
                    {(book.similarity ?? 0) > 0 && isSearching && (
                      <div className="absolute top-2 right-2 bg-black/80 text-[#ff4500] text-xs font-bold px-2 py-1 rounded border border-[#ff4500]/30 backdrop-blur-md">
                        {(book.similarity ?? 0).toFixed(1)}% Match
                      </div>
                    )}
                  </div>
                  <h3 className="mt-3 font-medium truncate group-hover:text-[#ff4500] transition-colors font-serif">
                    {book.title}
                  </h3>
                </div>
              ))}
            </div>

            {/* Empty State */}
            {isSearching && displayBooks.length === 0 && !error && (
              <div className="text-center py-20 text-white/40">
                No artifacts found matching your query.
              </div>
            )}

            {/* Pagination (Only show when NOT searching) */}
            {!isSearching && (
              <div className="flex justify-center gap-4 mt-10">
                <Button
                  variant="outline"
                  disabled={currentPage === 1}
                  onClick={() => setCurrentPage((p) => Math.max(1, p - 1))}
                  className="border-white/10 hover:bg-white/5 hover:text-[#ff4500]"
                >
                  <ChevronLeft className="w-4 h-4" />
                </Button>
                <span className="py-2 text-white/50 font-mono text-sm">
                  Page {currentPage} / {totalPages}
                </span>
                <Button
                  variant="outline"
                  disabled={currentPage === totalPages}
                  onClick={() =>
                    setCurrentPage((p) => Math.min(totalPages, p + 1))
                  }
                  className="border-white/10 hover:bg-white/5 hover:text-[#ff4500]"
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

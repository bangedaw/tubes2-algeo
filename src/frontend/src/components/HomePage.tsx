import { useEffect, useRef, useState } from "react";
import { Search, ChevronLeft, ChevronRight, Paperclip, X, AlertCircle, FileText, Image as ImageIcon } from "lucide-react";
import { useNavigate, useSearchParams } from "react-router-dom";
import { motion, type Variants } from "framer-motion"; // REVISI: Import type Variants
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
  searchBooksByDocument,
  type SearchResultItem,
} from "../services/searchService";
import type { Book } from "../types/book";
import { Footer } from "./Footer";

const BOOKS_PER_PAGE = 8;

const containerVariants: Variants = {
  hidden: { opacity: 0 },
  show: {
    opacity: 1,
    transition: {
      staggerChildren: 0.1 
    }
  }
};

const itemVariants: Variants = {
  hidden: { opacity: 0, scale: 0.8, y: 20 },
  show: { 
    opacity: 1, 
    scale: 1, 
    y: 0,
    transition: { type: "spring", stiffness: 300, damping: 24 } 
  }
};

const validateFileContent = async (file: File): Promise<{ isValid: boolean; error?: string }> => {
  const buffer = await file.slice(0, 4).arrayBuffer();
  const bytes = new Uint8Array(buffer);
  const header = Array.from(bytes).map(b => b.toString(16).padStart(2, "0")).join("");

  if (file.type.startsWith("image/")) {
    if (header === "89504e47") return { isValid: true };
    if (header.startsWith("ffd8ff")) return { isValid: true };
    return { isValid: false, error: "File corrupt or invalid image format." };
  }

  if (file.type === "text/plain" || file.name.endsWith(".txt")) {
    const textBuffer = await file.slice(0, 2048).arrayBuffer();
    const textBytes = new Uint8Array(textBuffer);
    for (let i = 0; i < textBytes.length; i++) {
      if (textBytes[i] === 0x00) {
        return { isValid: false, error: "Invalid text file (binary detected)." };
      }
    }
    return { isValid: true };
  }

  return { isValid: false, error: "Unsupported file type." };
};

export function HomePage() {
  const navigate = useNavigate();
  const [searchParams, setSearchParams] = useSearchParams();
  const fileInputRef = useRef<HTMLInputElement | null>(null);

  const pageParam = parseInt(searchParams.get("page") || "1", 10);
  const currentPage = isNaN(pageParam) || pageParam < 1 ? 1 : pageParam;

  const setPage = (newPage: number) => {
    setSearchParams(prev => {
        const next = new URLSearchParams(prev);
        next.set("page", newPage.toString());
        return next;
    });
    window.scrollTo(0, 0);
  };

  const [query, setQuery] = useState(searchParams.get("q") || "");
  const [isSearching, setIsSearching] = useState(!!searchParams.get("q"));
  const [searchResults, setSearchResults] = useState<SearchResultItem[] | null>(null);

  const [books, setBooks] = useState<Book[]>([]);
  const [totalBooks, setTotalBooks] = useState(0);
  const [totalPages, setTotalPages] = useState(1);
  const [isLoading, setIsLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);

  const [uploadDialogOpen, setUploadDialogOpen] = useState(false);
  const [uploadFile, setUploadFile] = useState<File | null>(null);
  const [previewUrl, setPreviewUrl] = useState<string | null>(null);
  const [uploadMode, setUploadMode] = useState<"image" | "text">("image");

  const displayStart = totalBooks === 0 ? 0 : (currentPage - 1) * BOOKS_PER_PAGE + 1;
  const displayEnd = Math.min(currentPage * BOOKS_PER_PAGE, totalBooks);

  useEffect(() => {
    const urlQuery = searchParams.get("q");

    if (urlQuery) {
        setQuery(urlQuery);
        setIsSearching(true);
        performTextSearch(urlQuery);
    } else {
        setQuery("");
        setIsSearching(false);
        
        setIsLoading(true);
        getBooks(currentPage, BOOKS_PER_PAGE)
        .then((res) => {
            setBooks(res.data);
            setTotalBooks(res.total);
            setTotalPages(res.totalPages);
            setSearchResults(null);
        })
        .catch((err) => setError(err.message))
        .finally(() => setIsLoading(false));
    }
  }, [currentPage, searchParams]);

  const performTextSearch = async (textQuery: string) => {
      setIsLoading(true);
      setError(null);
      try {
          const results = await searchBooksByText(textQuery);
          setSearchResults(results);
          setTotalBooks(results.length);
      } catch (err) {
          const msg = err instanceof Error ? err.message : "Search failed.";
          setError(msg);
      } finally {
          setIsLoading(false);
      }
  };

  const handleSearch = async (e?: React.FormEvent) => {
    e?.preventDefault();
    if (!query.trim()) {
      clearSearch();
      return;
    }
    setSearchParams({ q: query, page: "1" }); 
  };

  const handleFileUpload = async (e: React.ChangeEvent<HTMLInputElement>) => {
    const file = e.target.files?.[0];
    if (!file) return;

    setError(null);
    setUploadFile(null);
    setPreviewUrl(null);

    const validation = await validateFileContent(file);
    if (!validation.isValid) {
      setError(validation.error || "Invalid file.");
      if (fileInputRef.current) fileInputRef.current.value = "";
      return;
    }

    if (file.type.startsWith("image/")) {
        setUploadMode("image");
        setUploadFile(file);
        setPreviewUrl(URL.createObjectURL(file));
    } 
    else if (file.type === "text/plain" || file.name.endsWith(".txt")) {
        setUploadMode("text");
        setUploadFile(file);
        setPreviewUrl(null); 
    }
  };

  const executeUploadSearch = async () => {
      if (!uploadFile) return;
      setUploadDialogOpen(false);
      
      setSearchParams({}); 
      setIsSearching(true);
      setIsLoading(true);

      try {
          if (uploadMode === "image") {
              const results = await searchBooksByImage(uploadFile);
              setSearchResults(results);
              setTotalBooks(results.length);
          } else {
              const results = await searchBooksByDocument(uploadFile);
              setSearchResults(results);
              setTotalBooks(results.length);
          }
      } catch (err) {
          const msg = err instanceof Error ? err.message : "Search failed.";
          setError(msg);
          setIsLoading(false);
      } finally {
          setIsLoading(false);
      }
  };

  const clearSearch = () => {
    setQuery("");
    setSearchResults(null);
    setIsSearching(false);
    setUploadFile(null);
    setPreviewUrl(null);
    setError(null);
    setSearchParams({}); 
  };

  const displayBooks = isSearching
    ? searchResults?.map((r) => ({ ...r.book, similarity: r.similarity })) ?? []
    : books;

  const handleBookClick = (bookId: string) => {
      navigate(`/book/${bookId}`, { 
          state: { fromSearchParams: searchParams.toString() } 
      });
  };

  return (
    <div className="min-h-screen text-white pb-20">
      
      <div className="pt-20 pb-8 px-6 text-center">
        <h1 
            onClick={clearSearch}
            className="text-5xl font-bold font-serif cursor-pointer hover:text-[#ff4500] transition-colors"
        >
            LunarShelf
        </h1>
      </div>

      <div className="sticky top-4 z-50 px-6">
        <div className="max-w-3xl mx-auto rounded-full p-2 flex items-center gap-3 px-4 bg-white/10 border border-white/10 shadow-2xl backdrop-blur-xl">
            <Search className="w-5 h-5 text-white/40" />
            <form onSubmit={handleSearch} className="flex-1">
                <input
                type="text"
                value={query}
                onChange={(e) => setQuery(e.target.value)}
                placeholder="Search by title, content, or upload a .txt file..."
                className="w-full bg-transparent outline-none text-white h-10 placeholder:text-white/30 font-sans"
                />
            </form>
            {isSearching && (
                <button onClick={clearSearch} className="p-2 hover:text-red-500 transition-colors">
                <X className="w-4 h-4" />
                </button>
            )}

            <Dialog open={uploadDialogOpen} onOpenChange={setUploadDialogOpen}>
                <DialogTrigger asChild>
                <button className="p-2 hover:text-[#ff4500] transition-colors" title="Upload Image or Text">
                    <Paperclip className="w-5 h-5" />
                </button>
                </DialogTrigger>
                <DialogContent className="bg-[#0f0f0f] border-white/10 text-white sm:max-w-md">
                <DialogHeader>
                    <DialogTitle>Smart Search</DialogTitle>
                    <DialogDescription>
                    Upload an image for Visual Search (PCA) or a text file for Semantic Search (LSA).
                    </DialogDescription>
                </DialogHeader>
                
                <div className="mt-4 space-y-4">
                    <div
                        onClick={() => fileInputRef.current?.click()}
                        className="border-2 border-dashed border-white/20 h-40 flex flex-col items-center justify-center cursor-pointer hover:bg-white/5 rounded-xl transition-colors group"
                    >
                        {uploadFile ? (
                            uploadMode === "image" && previewUrl ? (
                                <img src={previewUrl} className="h-full w-full object-contain rounded-lg p-2" alt="preview" />
                            ) : (
                                <div className="flex flex-col items-center text-[#ff4500]">
                                    <FileText className="w-10 h-10 mb-2" />
                                    <span className="text-sm font-medium">{uploadFile.name}</span>
                                    <span className="text-xs text-white/50">Text file loaded</span>
                                </div>
                            )
                        ) : (
                            <>
                                <div className="flex gap-4 mb-2 text-white/40 group-hover:text-white/70 transition-colors">
                                    <ImageIcon className="w-8 h-8" />
                                    <FileText className="w-8 h-8" />
                                </div>
                                <span className="text-sm text-white/50">Click to upload Image or .txt</span>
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

                    {error && (
                        <div className="text-xs text-red-400 bg-red-900/20 p-2 rounded border border-red-900/50 flex items-center gap-2">
                            <AlertCircle className="w-4 h-4" />
                            {error}
                        </div>
                    )}

                    {uploadFile && !error && (
                        <div className="flex justify-between items-center bg-white/5 px-4 py-2 rounded">
                            <span className="text-sm truncate max-w-[200px]">{uploadFile.name}</span>
                            <button 
                                onClick={(e) => {
                                    e.stopPropagation();
                                    setUploadFile(null);
                                    setPreviewUrl(null);
                                    setQuery(""); 
                                    setError(null);
                                }}
                                className="text-white/50 hover:text-red-400"
                            >
                                <X className="w-4 h-4"/>
                            </button>
                        </div>
                    )}

                    <Button
                    onClick={executeUploadSearch}
                    disabled={!uploadFile || !!error}
                    className="w-full blood-button"
                    >
                    Search Artifacts
                    </Button>
                </div>
                </DialogContent>
            </Dialog>
        </div>
      </div>

      <main className="max-w-7xl mx-auto px-6 mt-8">
        {!isSearching && totalBooks > 0 && (
          <div className="flex justify-end mb-4">
            <span className="text-sm text-[#ff4500] font-mono">
              {displayStart}-{displayEnd} of {totalBooks} artifacts
            </span>
          </div>
        )}

        {error && !uploadDialogOpen && (
          <div className="p-4 bg-red-500/10 border border-red-500/20 text-red-200 rounded-lg mb-8 flex items-center gap-2">
            <AlertCircle className="w-5 h-5" />
            {error}
          </div>
        )}

        {isLoading ? (
          <div className="flex flex-col items-center justify-center py-20 gap-4">
            <div className="w-8 h-8 border-2 border-[#ff4500] border-t-transparent rounded-full animate-spin"></div>
            <span className="text-white/50">
                {isSearching ? "Searching archives..." : "Loading artifacts..."}
            </span>
          </div>
        ) : (
          <>
            {/* Animasi Grid */}
            <motion.div 
                className="grid grid-cols-2 md:grid-cols-4 gap-6"
                variants={containerVariants}
                initial="hidden"
                animate="show"
            >
              {displayBooks.map((book) => (
                <motion.div
                  key={book.id}
                  variants={itemVariants}
                  onClick={() => handleBookClick(book.id)}
                  className="group cursor-pointer flex flex-col h-full"
                >
                  <div className="aspect-[2/3] rounded-lg overflow-hidden bg-white/5 relative shadow-lg border border-white/5 group-hover:border-[#ff4500]/50 transition-colors">
                    <ImageWithFallback
                      src={book.coverFile}
                      alt={book.title}
                      className="w-full h-full object-cover transition-transform duration-500 group-hover:scale-110"
                    />
                  </div>
                  
                  <div className="mt-3 flex items-start justify-between gap-3">
                    <h3 className="text-sm font-medium text-white/90 truncate group-hover:text-[#ff4500] transition-colors font-serif flex-1" title={book.title}>
                        {book.title}
                    </h3>
                    
                    {(book.similarity ?? 0) > 0 && isSearching && (
                        <div className="shrink-0 text-[10px] font-bold text-[#ff4500] border border-[#ff4500] rounded-full px-2 py-0.5 bg-[#ff4500]/5 shadow-[0_0_10px_rgba(255,69,0,0.1)]">
                            {(book.similarity ?? 0).toFixed(1)}%
                        </div>
                    )}
                  </div>
                </motion.div>
              ))}
            </motion.div>

            {isSearching && displayBooks.length === 0 && !error && (
                <div className="text-center py-20 text-white/40">
                    No artifacts found matching your query.
                </div>
            )}

            {!isSearching && (
              <div className="flex justify-center gap-4 mt-10">
                <Button
                  variant="outline"
                  disabled={currentPage === 1}
                  onClick={() => setPage(Math.max(1, currentPage - 1))}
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
                  onClick={() => setPage(Math.min(totalPages, currentPage + 1))}
                  className="border-white/10 hover:bg-white/5 hover:text-[#ff4500]"
                >
                  <ChevronRight className="w-4 h-4" />
                </Button>
              </div>
            )}
          </>
        )}
      </main>
      <Footer />
    </div>
  );
}
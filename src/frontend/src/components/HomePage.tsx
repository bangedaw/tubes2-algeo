import { useEffect, useRef, useState } from "react";
import { Search, ChevronLeft, ChevronRight, Paperclip, X, AlertCircle, FileText, Image as ImageIcon } from "lucide-react";
import { useNavigate, useSearchParams } from "react-router-dom";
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
import { motion, type TargetAndTransition, type Transition } from "framer-motion";

const BOOKS_PER_PAGE = 8;

export function HomePage() {
  const navigate = useNavigate();
  const [searchParams, setSearchParams] = useSearchParams();
  const fileInputRef = useRef<HTMLInputElement | null>(null);

  // --- State ---
  const [query, setQuery] = useState(searchParams.get("q") || "");
  const [isSearching, setIsSearching] = useState(!!searchParams.get("q"));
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
  const [uploadMode, setUploadMode] = useState<"image" | "text">("image");

  const displayStart = totalBooks === 0 ? 0 : (currentPage - 1) * BOOKS_PER_PAGE + 1;
  const displayEnd = Math.min(currentPage * BOOKS_PER_PAGE, totalBooks);

  // --- Helper: Generate Page Numbers [1, 2, ..., 66] ---
  const generatePagination = (current: number, total: number) => {
    const delta = 2; // Jumlah halaman di kiri/kanan halaman aktif
    const range = [];
    const rangeWithDots = [];
    let l;

    for (let i = 1; i <= total; i++) {
      if (i === 1 || i === total || (i >= current - delta && i <= current + delta)) {
        range.push(i);
      }
    }

    for (const i of range) {
      if (l) {
        if (i - l === 2) {
          rangeWithDots.push(l + 1);
        } else if (i - l !== 1) {
          rangeWithDots.push("...");
        }
      }
      rangeWithDots.push(i);
      l = i;
    }

    return rangeWithDots;
  };

  // --- Effects: Handle Initialization, Navigation & Restore State ---
  useEffect(() => {
    const urlQuery = searchParams.get("q");
    
    // 1. CEK SESSION STORAGE (Untuk Restore Hasil Image Search saat Back)
    const savedImgResults = sessionStorage.getItem("lunar_img_results");
    const savedImgPreview = sessionStorage.getItem("lunar_img_preview");

    // Jika ada simpanan hasil gambar DAN tidak ada query teks baru di URL
    if (savedImgResults && !urlQuery) {
        try {
            const parsedResults = JSON.parse(savedImgResults);
            
            setSearchResults(parsedResults);
            setTotalBooks(parsedResults.length);
            setPreviewUrl(savedImgPreview);
            setUploadFile(new File([""], "Restored Image")); // Dummy file agar UI upload tidak kosong
            setUploadMode("image");
            setIsSearching(true);
            setIsLoading(false);
            
            return; // PENTING: Stop di sini agar tidak tertimpa load buku biasa
        } catch (e) {
            console.error("Failed to restore state:", e);
            sessionStorage.removeItem("lunar_img_results");
            sessionStorage.removeItem("lunar_img_preview");
        }
    }

    // 2. TEXT SEARCH (Jika ada ?q=... di URL)
    if (urlQuery) {
        setQuery(urlQuery);
        setIsSearching(true);
        setUploadFile(null); 
        setPreviewUrl(null);
        
        performTextSearch(urlQuery);
    } 
    // 3. DEFAULT LOAD (Halaman Awal / Pagination Biasa)
    else {
        setQuery("");
        setIsSearching(false);
        setSearchResults(null); // Reset hasil pencarian
        
        setIsLoading(true);
        getBooks(currentPage, BOOKS_PER_PAGE)
            .then((res) => {
                setBooks(res.data);
                setTotalBooks(res.total);
                setTotalPages(res.totalPages);
            })
            .catch((err) => setError(err.message || "Failed to load books"))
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
    
    // Bersihkan state gambar karena user melakukan pencarian teks baru
    sessionStorage.removeItem("lunar_img_results");
    sessionStorage.removeItem("lunar_img_preview");
    setUploadFile(null);
    setPreviewUrl(null);

    if (!query.trim()) {
      clearSearch();
      return;
    }
    setSearchParams({ q: query }); 
  };

  const handleFileUpload = async (e: React.ChangeEvent<HTMLInputElement>) => {
    const file = e.target.files?.[0];
    if (!file) return;

    setError(null);

    if (file.type.startsWith("image/")) {
        setUploadMode("image");
        setUploadFile(file);
        setPreviewUrl(URL.createObjectURL(file));
    } 
    else if (file.type === "text/plain") {
        setUploadMode("text");
        setUploadFile(file);
        setPreviewUrl(null);
    } else {
        setError("Unsupported file type. Please upload an Image or .txt file.");
    }
  };

  const executeUploadSearch = async () => {
      if (!uploadFile) return;
      setUploadDialogOpen(false);
      
      // Reset URL query karena upload search (image/doc) bersifat lokal state
      setSearchParams({}); 
      setQuery(""); 
      setIsSearching(true);
      setIsLoading(true);

      try {
          if (uploadMode === "image") {
              const results = await searchBooksByImage(uploadFile);
              setSearchResults(results);
              setTotalBooks(results.length);

              // SIMPAN KE STORAGE (Save State)
              sessionStorage.setItem("lunar_img_results", JSON.stringify(results));
              if (previewUrl) sessionStorage.setItem("lunar_img_preview", previewUrl);

          } else {
              // Text document search - jangan simpan state gambar
              sessionStorage.removeItem("lunar_img_results");
              sessionStorage.removeItem("lunar_img_preview");
              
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
    // Bersihkan semua storage
    sessionStorage.removeItem("lunar_img_results");
    sessionStorage.removeItem("lunar_img_preview");

    setQuery("");
    setSearchResults(null);
    setIsSearching(false);
    setCurrentPage(1);
    setUploadFile(null);
    setPreviewUrl(null);
    setError(null);
    setSearchParams({}); 
  };

  // --- Animation Variants (Framer Motion) ---
  const containerVariants = {
    hidden: { opacity: 0 },
    visible: {
      opacity: 1,
      transition: {
        staggerChildren: 0.1
      } as Transition
    }
  };

  const itemVariants = {
    hidden: { y: 20, opacity: 0 } as TargetAndTransition,
    visible: {
      y: 0,
      opacity: 1,
      transition: { type: "spring", stiffness: 100 } as Transition
    } as TargetAndTransition
  };

  const displayBooks = isSearching
    ? searchResults?.map((r) => ({ ...r.book, similarity: r.similarity })) ?? []
    : books;

  return (
    <div className="min-h-screen text-white flex flex-col">
      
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

                    {uploadFile && (
                        <div className="flex justify-between items-center bg-white/5 px-4 py-2 rounded">
                            <span className="text-sm truncate max-w-[200px]">{uploadFile.name}</span>
                            <button 
                                onClick={(e) => {
                                    e.stopPropagation();
                                    setUploadFile(null);
                                    setPreviewUrl(null);
                                    setQuery(""); 
                                }}
                                className="text-white/50 hover:text-red-400"
                            >
                                <X className="w-4 h-4"/>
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
      </div>

      <main className="max-w-7xl mx-auto px-6 mt-8 flex-1 w-full pb-20">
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
                {isSearching ? "Searching archives..." : "Loading artifacts..."}
            </span>
          </div>
        ) : (
          <>
            <motion.div 
              className="grid grid-cols-2 md:grid-cols-4 gap-6"
              variants={containerVariants}
              initial="hidden"
              animate="visible"
              key={currentPage}
            >
              {displayBooks.map((book) => (
                <motion.div
                  key={book.id}
                  variants={itemVariants}
                  onClick={() => navigate(`/book/${book.id}`)}
                  className="group cursor-pointer flex flex-col h-full"
                  whileHover={{ scale: 1.02 }}
                  whileTap={{ scale: 0.98 }}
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

            {!isSearching && totalPages > 1 && (
              <div className="flex justify-center items-center gap-2 mt-12 flex-wrap">
                <Button
                  variant="outline"
                  size="icon"
                  disabled={currentPage === 1}
                  onClick={() => setCurrentPage((p) => Math.max(1, p - 1))}
                  className="border-white/10 hover:bg-white/5 hover:text-[#ff4500] bg-transparent text-white"
                >
                  <ChevronLeft className="w-4 h-4" />
                </Button>

                {generatePagination(currentPage, totalPages).map((page, idx) => (
                  page === "..." ? (
                    <span key={`dots-${idx}`} className="px-2 text-white/40">...</span>
                  ) : (
                    <Button
                      key={page}
                      variant={currentPage === page ? "default" : "outline"}
                      onClick={() => setCurrentPage(Number(page))}
                      className={`min-w-[36px] ${
                        currentPage === page 
                          ? "bg-[#ff4500] text-white hover:bg-[#ff4500]/90 border-none" 
                          : "bg-transparent border-white/10 text-white hover:bg-white/5 hover:text-[#ff4500]"
                      }`}
                    >
                      {page}
                    </Button>
                  )
                ))}

                <Button
                  variant="outline"
                  size="icon"
                  disabled={currentPage === totalPages}
                  onClick={() => setCurrentPage((p) => Math.min(totalPages, p + 1))}
                  className="border-white/10 hover:bg-white/5 hover:text-[#ff4500] bg-transparent text-white"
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
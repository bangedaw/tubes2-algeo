import { useEffect, useMemo, useRef, useState } from "react";
// HAPUS BookOpen dari import karena tidak dipakai
import { Search, ChevronLeft, ChevronRight, Paperclip, X, AlertCircle } from "lucide-react";
import { useNavigate } from "react-router-dom";
import { Button } from "./ui/button";
import {
  Dialog, DialogContent, DialogHeader, DialogTitle, DialogTrigger, DialogDescription
} from "./ui/dialog";
import { ImageWithFallback } from "../figma/ImageWithFallback";
import { getBooks } from "../services/bookService";
import { type Book } from "../types/book";

const BOOKS_PER_PAGE = 8;

export function HomePage() {
  const navigate = useNavigate();
  const fileInputRef = useRef<HTMLInputElement | null>(null);
  const [searchQuery, setSearchQuery] = useState("");
  const [currentPage, setCurrentPage] = useState(1);
  const [uploadDialogOpen, setUploadDialogOpen] = useState(false);
  const [uploadedImage, setUploadedImage] = useState<string | null>(null);
  const [uploadedText, setUploadedText] = useState<string | null>(null);
  const [uploadedFileName, setUploadedFileName] = useState<string | null>(null);
  
  // State Data
  const [books, setBooks] = useState<Book[]>([]);
  const [totalBooks, setTotalBooks] = useState(0);
  const [totalPages, setTotalPages] = useState(1);
  const [isLoading, setIsLoading] = useState(false);
  const [fetchError, setFetchError] = useState<string | null>(null);

  // Filter Logic
  const filteredBooks = useMemo(() => {
    const query = searchQuery.trim().toLowerCase();
    if (!query) return books;
    return books.filter((book) => book.title.toLowerCase().includes(query));
  }, [books, searchQuery]);

  // Pagination Logic
  const effectivePage = Math.min(Math.max(1, currentPage), Math.max(totalPages, 1));
  const currentPageStartIndex = (effectivePage - 1) * BOOKS_PER_PAGE;
  const displayStart = filteredBooks.length === 0 ? 0 : currentPageStartIndex + 1;
  const displayEnd = filteredBooks.length === 0 ? 0 : Math.min(currentPageStartIndex + filteredBooks.length, totalBooks);

  // Fetch Data
  useEffect(() => {
    let isMounted = true;
    setIsLoading(true);
    setFetchError(null);

    getBooks(effectivePage, BOOKS_PER_PAGE)
      .then((response) => {
        if (!isMounted) return;
        setBooks(response.data);
        setTotalBooks(response.total);
        setTotalPages(response.totalPages || 1);
      })
      .catch((error) => {
        if (!isMounted) return;
        // Set error message
        setFetchError(error.message || "Failed to load books.");
        setBooks([]);
      })
      .finally(() => {
        if (isMounted) setIsLoading(false);
      });

    return () => { isMounted = false; };
  }, [effectivePage]);

  // Handlers
  const handleSearchChange = (e: React.ChangeEvent<HTMLInputElement>) => {
    setSearchQuery(e.target.value);
    setCurrentPage(1);
  };

  const processFile = (file: File) => {
    setUploadedFileName(file.name);
    if (file.type.startsWith("image/")) {
      const reader = new FileReader();
      reader.onload = () => { setUploadedImage(reader.result as string); setUploadedText(null); };
      reader.readAsDataURL(file);
    } else {
      const reader = new FileReader();
      reader.onload = () => { setUploadedText(reader.result as string); setUploadedImage(null); };
      reader.readAsText(file);
    }
  };

  const handleFileChange = (e: React.ChangeEvent<HTMLInputElement>) => {
    if (e.target.files?.[0]) processFile(e.target.files[0]);
  };

  const clearUpload = () => {
    setUploadedFileName(null);
    setUploadedImage(null);
    setUploadedText(null);
    if (fileInputRef.current) fileInputRef.current.value = "";
  };

  return (
    <div className="min-h-screen text-white selection:bg-[#ff4500] selection:text-white pb-20">
      
      {/* HERO SECTION */}
      <section className="relative pt-32 pb-20 px-6 text-center overflow-hidden">
        {/* Decorative Glow */}
        <div className="absolute top-0 left-1/2 -translate-x-1/2 w-[600px] h-[600px] bg-[#ff4500] rounded-full blur-[120px] opacity-20 pointer-events-none" />
        
        <div className="relative z-10 space-y-6">
          <h1 className="text-5xl md:text-7xl font-bold tracking-tight text-transparent bg-clip-text bg-gradient-to-b from-white to-white/60 drop-shadow-sm">
            Discover Your Next <br />
            <span className="italic text-[#ff4500]">Obsession</span>
          </h1>
          <p className="text-lg md:text-xl text-white/60 max-w-2xl mx-auto font-light">
            Explore a universe of stories powered by Eigen-based semantic search.
          </p>
        </div>
      </section>

      {/* SEARCH BAR CONTAINER */}
      <div className="px-4 sm:px-6 lg:px-8 sticky top-6 z-50">
        <div className="max-w-3xl mx-auto glass-panel rounded-full p-2 shadow-2xl shadow-black/50 transition-all duration-300 focus-within:shadow-[#ff4500]/20 focus-within:border-[#ff4500]/30">
          <div className="flex items-center gap-3 px-2">
            <Search className="w-5 h-5 text-white/40 ml-2" />
            <input
              type="text"
              value={searchQuery}
              onChange={handleSearchChange}
              placeholder="Search by title, author, or keyword..."
              className="flex-1 bg-transparent border-none outline-none text-white placeholder-white/40 h-10"
            />
            
            {/* UPLOAD DIALOG */}
            <Dialog open={uploadDialogOpen} onOpenChange={setUploadDialogOpen}>
              <DialogTrigger asChild>
                <button className="p-2 rounded-full hover:bg-white/10 text-white/60 hover:text-[#ff4500] transition-colors">
                  <Paperclip className="w-5 h-5" />
                </button>
              </DialogTrigger>
              <DialogContent className="bg-[#0f0f0f] border border-white/10 text-white sm:max-w-md">
                <DialogHeader>
                  <DialogTitle className="text-xl font-serif">Visual & Text Search</DialogTitle>
                  <DialogDescription className="text-white/50">
                    Upload a book cover or text snippet to find similar books.
                  </DialogDescription>
                </DialogHeader>
                
                <div className="space-y-4 mt-4">
                  {uploadedImage || uploadedText ? (
                    <div className="relative rounded-xl overflow-hidden border border-white/10 bg-black/20 p-4">
                        <button onClick={clearUpload} className="absolute top-2 right-2 p-1 bg-black/50 rounded-full hover:bg-red-500/80 transition-colors">
                            <X className="w-4 h-4" />
                        </button>
                        {uploadedImage && (
                            <img src={uploadedImage} alt="Preview" className="w-full h-48 object-contain rounded-lg" />
                        )}
                        {uploadedText && (
                            <div className="h-48 overflow-auto text-xs font-mono text-white/70 bg-black/40 p-2 rounded">
                                {uploadedText}
                            </div>
                        )}
                        <p className="text-xs text-center mt-2 text-[#ff4500]">{uploadedFileName}</p>
                    </div>
                  ) : (
                    <div 
                        onClick={() => fileInputRef.current?.click()}
                        className="border-2 border-dashed border-white/10 rounded-xl h-48 flex flex-col items-center justify-center cursor-pointer hover:border-[#ff4500]/50 hover:bg-[#ff4500]/5 transition-all gap-3 group"
                    >
                        <div className="p-3 rounded-full bg-white/5 group-hover:scale-110 transition-transform">
                            <Paperclip className="w-6 h-6 text-white/40" />
                        </div>
                        <p className="text-sm text-white/40">Click to upload image or text</p>
                    </div>
                  )}
                  <input ref={fileInputRef} type="file" className="hidden" onChange={handleFileChange} accept="image/*,.txt" />
                  
                  <Button className="w-full blood-button h-12 text-base">
                    {uploadedImage ? "Find Similar Covers" : "Analyze Text"}
                  </Button>
                </div>
              </DialogContent>
            </Dialog>
          </div>
        </div>
      </div>

      {/* BOOK GRID */}
      <main className="max-w-7xl mx-auto px-6 py-16">
        <div className="flex items-center justify-between mb-8">
            <h2 className="text-3xl text-white/90">Library Collection</h2>
            <span className="text-sm text-[#ff4500] font-mono">
                {displayStart}-{displayEnd} of {totalBooks}
            </span>
        </div>

        {/* ERROR DISPLAY - Menggunakan variable fetchError */}
        {fetchError && (
          <div className="mb-8 p-4 rounded-lg border border-red-500/20 bg-red-500/10 flex items-center gap-3 text-red-200">
            <AlertCircle className="w-5 h-5 text-red-500" />
            <span>{fetchError} - Please ensure the backend server is running.</span>
          </div>
        )}

        {isLoading ? (
            <div className="flex h-64 items-center justify-center">
                <div className="animate-spin rounded-full h-12 w-12 border-t-2 border-b-2 border-[#ff4500]"></div>
            </div>
        ) : filteredBooks.length === 0 && !fetchError ? (
            <div className="text-center py-20 opacity-50">No books found in the archives.</div>
        ) : (
            <div className="grid grid-cols-2 md:grid-cols-3 lg:grid-cols-4 gap-6">
                {filteredBooks.map((book) => (
                    <div 
                        key={book.id}
                        onClick={() => navigate(`/book/${book.id}`)}
                        className="group relative cursor-pointer"
                    >
                        {/* Card Glass Background */}
                        <div className="absolute inset-0 bg-white/5 rounded-xl -rotate-1 group-hover:rotate-0 transition-transform duration-300" />
                        
                        <div className="relative glass-panel rounded-xl p-3 h-full transition-all duration-300 group-hover:-translate-y-2 group-hover:border-[#ff4500]/30 group-hover:shadow-[0_0_30px_-5px_rgba(255,69,0,0.3)]">
                            <div className="aspect-[2/3] w-full overflow-hidden rounded-lg bg-black/40 relative">
                                <ImageWithFallback 
                                    src={book.coverFile} 
                                    alt={book.title} 
                                    className="w-full h-full object-cover transition-transform duration-500 group-hover:scale-110" 
                                />
                                <div className="absolute inset-0 bg-gradient-to-t from-black/80 via-transparent to-transparent opacity-0 group-hover:opacity-100 transition-opacity duration-300" />
                            </div>
                            
                            <div className="mt-4 px-1 space-y-1">
                                <h3 className="text-lg leading-tight line-clamp-1 group-hover:text-[#ff4500] transition-colors">
                                    {book.title}
                                </h3>
                                <div className="flex items-center justify-between">
                                    <span className="text-xs font-sans text-white/40 uppercase tracking-wider">Available</span>
                                    {book.similarity > 0 && (
                                        <span className="text-xs font-bold text-[#ff4500] bg-[#ff4500]/10 px-2 py-1 rounded-full">
                                            {book.similarity}% Match
                                        </span>
                                    )}
                                </div>
                            </div>
                        </div>
                    </div>
                ))}
            </div>
        )}

        {/* PAGINATION */}
        <div className="mt-16 flex justify-center items-center gap-4">
            <Button
                variant="outline"
                onClick={() => setCurrentPage(p => Math.max(1, p - 1))}
                disabled={effectivePage === 1}
                className="bg-transparent border-white/10 text-white hover:bg-white/10 hover:text-[#ff4500] disabled:opacity-30"
            >
                <ChevronLeft className="w-4 h-4" />
            </Button>
            <span className="font-mono text-white/50">Page {effectivePage} of {totalPages}</span>
            <Button
                variant="outline"
                onClick={() => setCurrentPage(p => Math.min(totalPages, p + 1))}
                disabled={effectivePage === totalPages}
                className="bg-transparent border-white/10 text-white hover:bg-white/10 hover:text-[#ff4500] disabled:opacity-30"
            >
                <ChevronRight className="w-4 h-4" />
            </Button>
        </div>
      </main>
    </div>
  );
}
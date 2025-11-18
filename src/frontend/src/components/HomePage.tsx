import { useEffect, useMemo, useRef, useState } from "react";
import {
  Search,
  ChevronLeft,
  ChevronRight,
  Paperclip,
  X,
  Moon,
  Sun,
} from "lucide-react";
import { useNavigate } from "react-router-dom";
import libraryBackground from "../assets/bgpic.jpg";

import { Button } from "./ui/button";
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogHeader,
  DialogTitle,
  DialogTrigger,
} from "./ui/dialog";
import { ImageWithFallback } from "../figma/ImageWithFallback";
import { usePersistentDarkMode } from "../hooks/usePersistentDarkMode";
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
  const [isDragging, setIsDragging] = useState(false);
  const { isDarkMode, setIsDarkMode } = usePersistentDarkMode();

  const [books, setBooks] = useState<Book[]>([]);
  const [totalBooks, setTotalBooks] = useState(0);
  const [totalPages, setTotalPages] = useState(1);
  const [isLoading, setIsLoading] = useState(false);
  const [fetchError, setFetchError] = useState<string | null>(null);

  const filteredBooks = useMemo(() => {
    const query = searchQuery.trim().toLowerCase();
    if (!query) {
      return books;
    }
    return books.filter((book) => {
      return book.title.toLowerCase().includes(query);
    });
  }, [books, searchQuery]);

  const effectivePage = Math.min(Math.max(1, currentPage), Math.max(totalPages, 1));
  const currentPageStartIndex = (effectivePage - 1) * BOOKS_PER_PAGE;
  const displayStart = filteredBooks.length === 0 ? 0 : currentPageStartIndex + 1;
  const displayEnd =
    filteredBooks.length === 0
      ? 0
      : Math.min(currentPageStartIndex + filteredBooks.length, totalBooks);

  useEffect(() => {
    let isMounted = true;
    // eslint-disable-next-line react-hooks/set-state-in-effect
    setIsLoading(true);
    setFetchError(null);

    getBooks(effectivePage, BOOKS_PER_PAGE)
      .then((response) => {
        if (!isMounted) {
          return;
        }
        setBooks(response.data);
        setTotalBooks(response.total);
        setTotalPages(response.totalPages || 1);
      })
      .catch((error) => {
        if (!isMounted) {
          return;
        }
        setFetchError(error.message || "Failed to load books.");
        setBooks([]);
        setTotalBooks(0);
        setTotalPages(1);
      })
      .finally(() => {
        if (isMounted) {
          setIsLoading(false);
        }
      });

    return () => {
      isMounted = false;
    };
  }, [effectivePage]);

  const handleSearchChange = (event: React.ChangeEvent<HTMLInputElement>) => {
    setSearchQuery(event.target.value);
    setCurrentPage(1);
  };

  const processFile = (file: File) => {
    setUploadedFileName(file.name);
    if (file.type.startsWith("image/")) {
      const reader = new FileReader();
      reader.onload = () => {
        setUploadedImage(reader.result as string);
        setUploadedText(null);
      };
      reader.readAsDataURL(file);
    } else if (file.type === "text/plain" || file.name.toLowerCase().endsWith(".txt")) {
      const reader = new FileReader();
      reader.onload = () => {
        setUploadedText(reader.result as string);
        setUploadedImage(null);
      };
      reader.readAsText(file);
    }
  };

  const handleFileChange = (event: React.ChangeEvent<HTMLInputElement>) => {
    const file = event.target.files?.[0];
    if (file) {
      processFile(file);
    }
  };

  const handleDragOver = (event: React.DragEvent<HTMLDivElement>) => {
    event.preventDefault();
    setIsDragging(true);
  };

  const handleDragLeave = () => {
    setIsDragging(false);
  };

  const handleDrop = (event: React.DragEvent<HTMLDivElement>) => {
    event.preventDefault();
    setIsDragging(false);
    const file = event.dataTransfer.files?.[0];
    if (file) {
      processFile(file);
    }
  };

  const clearUpload = () => {
    setUploadedFileName(null);
    setUploadedImage(null);
    setUploadedText(null);
    if (fileInputRef.current) {
      fileInputRef.current.value = "";
    }
  };

  const handlePageChange = (page: number) => {
    if (page >= 1 && page <= Math.max(totalPages, 1)) {
      setCurrentPage(page);
      window.scrollTo({ top: 0, behavior: "smooth" });
    }
  };

  const paginationValues = useMemo(() => {
    const pages: (number | string)[] = [];

    if (totalPages <= 5) {
      for (let i = 1; i <= totalPages; i += 1) {
        pages.push(i);
      }
      return pages;
    }

    pages.push(1);

    if (effectivePage > 3) {
      pages.push("left-ellipsis");
    }

    const start = Math.max(2, effectivePage - 1);
    const end = Math.min(totalPages - 1, effectivePage + 1);

    for (let i = start; i <= end; i += 1) {
      pages.push(i);
    }

    if (effectivePage < totalPages - 2) {
      pages.push("right-ellipsis");
    }

    pages.push(totalPages);
    return pages;
  }, [effectivePage, totalPages]);

  const darkModeBackground = isDarkMode ? "bg-[#1a1a1a]" : "bg-white";
  const booksSectionBackground = isDarkMode ? "bg-[#2d2d2d]" : "bg-white";
  const headingColor = isDarkMode ? "text-[#D5B893]" : "text-[#25344F]";
  const subHeadingColor = isDarkMode ? "text-[#9ca3af]" : "text-[#617891]";

  const renderUploadState = () => {
    if (uploadedImage) {
      return (
        <div className="flex flex-col gap-4">
          <div className="relative aspect-[3/4] rounded-lg border-2 border-[#25344F]/60 bg-white shadow-md">
            <ImageWithFallback
              src={uploadedImage}
              alt="Uploaded preview"
              className="h-full w-full rounded-lg object-cover"
            />
          </div>
          <Button className="w-full rounded-lg bg-[#25344F] text-white hover:bg-[#1a253a]">
            Search by Image
          </Button>
        </div>
      );
    }

    if (uploadedText) {
      return (
        <div className="flex flex-col gap-4">
          <div className="rounded-lg border border-[#25344F]/30 bg-white">
            <div className="flex items-center gap-2 border-b border-[#D5B893] px-4 py-2">
              <Paperclip className="h-5 w-5 text-[#617891]" />
              <span className="text-sm text-[#25344F]">{uploadedFileName}</span>
            </div>
            <div className="max-h-96 overflow-auto p-4">
              <pre className="whitespace-pre-wrap font-mono text-sm text-[#617891]">
                {uploadedText}
              </pre>
            </div>
          </div>
          <Button className="w-full rounded-lg bg-[#25344F] text-white hover:bg-[#1a253a]">
            Search by Content
          </Button>
        </div>
      );
    }

    return (
      <div
        className={`flex h-64 flex-col items-center justify-center gap-3 rounded-2xl border-2 border-dashed ${
          isDragging ? "border-[#25344F] bg-[#25344F]/5" : "border-[#D5B893]"
        } transition-colors duration-500`}
        onDragOver={handleDragOver}
        onDragLeave={handleDragLeave}
        onDrop={handleDrop}
      >
        <Paperclip className="h-10 w-10 text-[#617891]" />
        <div className="text-center">
          <p className="text-[#25344F]">Klik atau drag file untuk upload</p>
          <p className="text-sm text-[#617891]">PNG, JPG, JPEG, atau TXT (MAX. 5MB)</p>
        </div>
        <Button
          variant="outline"
          className="rounded-lg border-[#25344F] text-[#25344F] hover:bg-[#25344F]/5"
          onClick={() => fileInputRef.current?.click()}
        >
          Pilih File
        </Button>
      </div>
    );
  };

  return (
    <div className={`min-h-screen ${darkModeBackground} transition-colors duration-500`}>
      <section
        className="relative overflow-hidden rounded-b-3xl"
        style={{
          backgroundImage: `url(${libraryBackground})`,
          backgroundSize: "cover",
          backgroundPosition: "center",
          backgroundColor: "#25344F",
        }}
      >
        <div className="absolute inset-0 bg-black/70" />
        <div className="relative z-10 mx-auto max-w-5xl px-4 pt-20 pb-32 text-center text-white sm:px-6 lg:px-8">
          <h1>Discover Your Next Favorite Book</h1>
          <p className="mt-4 text-xl text-[#D5B893]">Explore thousands of books from every genre</p>
        </div>
      </section>

      <div className="px-4 sm:px-6 lg:px-8">
        <div
          className={`sticky top-0 z-50 -mt-12 rounded-2xl px-4 py-4 shadow-2xl transition-colors duration-500 sm:px-6 ${
            isDarkMode ? "bg-[#1a1a1a]" : "bg-[#25344F]"
          }`}
        >
            <div className="flex flex-col gap-4 md:flex-row md:items-center">
              <div
                className="flex flex-1 items-center gap-3 rounded-full px-4 py-3 transition-all duration-300"
                style={{
                  backgroundColor: isDarkMode ? "#2d2d2d" : "#ffffff",
                  border: isDarkMode ? "1px solid #404040" : "1px solid #e5e7eb",
                  boxShadow: "0 1px 3px rgba(0, 0, 0, 0.1)",
                }}
              >
                <Search
                  className="h-5 w-5 flex-shrink-0"
                  style={{ color: isDarkMode ? "#9ca3af" : "#6b7280" }}
                />
                <input
                  type="text"
                  value={searchQuery}
                  onChange={handleSearchChange}
                  placeholder="Search books..."
                  aria-label="Search books"
                  className="search-input flex-1 bg-transparent text-base outline-none transition-colors duration-300"
                  style={{
                    color: isDarkMode ? "#f3f4f6" : "#25344F",
                    caretColor: isDarkMode ? "#D5B893" : "#25344F",
                  }}
                />
                <Dialog open={uploadDialogOpen} onOpenChange={setUploadDialogOpen}>
                  <DialogTrigger asChild>
                    <button
                      type="button"
                      aria-label="Upload file"
                      title="Upload image or text file"
                      className={`rounded-full p-2.5 text-base transition-all duration-200 focus:outline-none focus-visible:ring-2 focus-visible:ring-[#D5B893] ${
                        isDarkMode
                          ? "text-white hover:bg-white/10 hover:text-[#D5B893]"
                          : "text-[#617891] hover:bg-[#617891]/10 hover:text-[#25344F]"
                      }`}
                    >
                      <Paperclip className="h-5 w-5 transition-transform duration-200 hover:scale-110" />
                    </button>
                  </DialogTrigger>
                  <DialogContent
                    className="max-w-lg rounded-2xl p-6 shadow-lg"
                    style={{
                      backgroundColor: isDarkMode ? "#1f1f1f" : "#ffffff",
                    }}
                  >
                    <DialogHeader>
                      <DialogTitle
                        style={{ color: isDarkMode ? "#D5B893" : "#25344F" }}
                      >
                        Upload File
                      </DialogTitle>
                      <DialogDescription
                        style={{ color: isDarkMode ? "#9ca3af" : "#617891" }}
                      >
                        Upload an image or text file to search for matching books
                      </DialogDescription>
                    </DialogHeader>
                    {(uploadedImage || uploadedText) && (
                      <button
                        type="button"
                        onClick={clearUpload}
                        className="absolute right-4 top-4 rounded-full p-1.5 text-[#6b7280] transition-all duration-200 hover:scale-110 hover:text-[#25344F] focus:outline-none focus-visible:ring-2 focus-visible:ring-[#25344F]/40"
                      >
                        <X className="h-4 w-4" />
                      </button>
                    )}
                    <label
                    htmlFor="file-upload"
                    className="block cursor-pointer"
                    onClick={() => fileInputRef.current?.click()}
                  >
                    {renderUploadState()}
                  </label>
                  <input
                    ref={fileInputRef}
                    id="file-upload"
                    type="file"
                    accept="image/png,image/jpeg,image/jpg,.txt,text/plain"
                    className="hidden"
                    onChange={handleFileChange}
                  />
                </DialogContent>
              </Dialog>
            </div>
            <div className="flex items-center justify-end">
              <div
                onClick={() => setIsDarkMode(!isDarkMode)}
                onKeyDown={(event) => {
                  if (event.key === "Enter" || event.key === " ") {
                    event.preventDefault();
                    setIsDarkMode(!isDarkMode);
                  }
                }}
                role="switch"
                aria-checked={isDarkMode}
                tabIndex={0}
                className="relative flex w-20 items-center justify-between rounded-full px-1 py-1 transition-all duration-300 focus:outline-none focus:ring-2 focus:ring-[#D5B893]"
                style={{
                  height: "36px",
                  backgroundColor: isDarkMode ? "#25344F" : "#f3f4f6",
                  cursor: "pointer",
                }}
              >
                <Sun
                  className="z-10 h-4 w-4 transition-colors duration-300"
                  style={{
                    color: isDarkMode ? "#9ca3af" : "#D5B893",
                    marginLeft: "4px",
                  }}
                />
                <div
                  className="absolute rounded-full shadow-md transition-all duration-300"
                  style={{
                    width: "28px",
                    height: "28px",
                    left: "4px",
                    top: "4px",
                    backgroundColor: isDarkMode ? "#1a1a1a" : "#ffffff",
                    transform: isDarkMode ? "translateX(44px)" : "translateX(0px)",
                  }}
                />
                <Moon
                  className="z-10 h-4 w-4 transition-colors duration-300"
                  style={{
                    color: isDarkMode ? "#D5B893" : "#9ca3af",
                    marginRight: "4px",
                  }}
                />
              </div>
            </div>
          </div>
        </div>
      </div>

      <section
        className={`relative z-10 -mt-8 min-h-screen rounded-t-3xl px-4 pb-16 pt-16 sm:px-6 lg:px-8 ${booksSectionBackground} transition-colors duration-500`}
      >
        <div className="mx-auto max-w-6xl">
          <div className="flex flex-col gap-2 pb-8">
            <h2 className={headingColor}>All Books</h2>
            <p className={subHeadingColor}>
              Showing {displayStart}-{displayEnd} of {totalBooks} books
            </p>
          </div>

          {fetchError && (
            <div className="mb-6 rounded-2xl border border-[#632024] bg-[#632024]/10 p-6 text-[#632024]">
              {fetchError}
            </div>
          )}

          {isLoading ? (
            <div className="flex items-center justify-center rounded-2xl border border-dashed border-[#D5B893] p-12 text-[#617891]">
              Loading books...
            </div>
          ) : filteredBooks.length === 0 ? (
            <div className="rounded-2xl border border-dashed border-[#D5B893] p-8 text-center text-[#617891]">
              No books match your search.
            </div>
          ) : (
            <div className="grid grid-cols-2 gap-6 md:grid-cols-3 lg:grid-cols-4">
              {filteredBooks.map((book) => (
                <button
                  key={book.id}
                  type="button"
                  onClick={() => navigate(`/book/${book.id}`)}
                  className={`flex flex-col gap-3 rounded-2xl p-4 shadow-md transition-colors duration-500 hover:scale-105 ${
                    isDarkMode ? "bg-[#1f1f1f]" : "bg-white"
                  }`}
                  style={{
                    transitionProperty: "transform, background-color, color, border-color",
                  }}
                >
                  <div className="aspect-[2/3] w-full overflow-hidden rounded-lg shadow-md">
                    <ImageWithFallback
                      src={book.coverFile}
                      alt={book.title}
                      className="h-full w-full rounded-lg object-cover"
                    />
                  </div>
                  <div className="flex flex-col text-left">
                    <h3
                      className="mb-1 line-clamp-2 font-semibold transition-colors duration-500"
                      style={{ color: isDarkMode ? "#D5B893" : "#25344F" }}
                    >
                      {book.title}
                    </h3>
                    <p
                      className="text-sm transition-colors duration-500"
                      style={{ color: isDarkMode ? "#9ca3af" : "#617891" }}
                    >
                      {book.similarity}% Match
                    </p>
                  </div>
                </button>
              ))}
            </div>
          )}

          {totalPages > 1 && (
            <div className="mt-12 flex items-center justify-center gap-3">
              <Button
                variant="outline"
                onClick={() => handlePageChange(effectivePage - 1)}
                disabled={effectivePage === 1}
                className={`h-12 min-w-[3rem] rounded-2xl border-2 transition-colors duration-500 ${
                  effectivePage === 1
                    ? "border-[#D5D5D5] bg-white text-[#9ca3af]"
                    : `${
                        isDarkMode ? "bg-[#3a3a3a] text-[#D5B893]" : "bg-white text-[#25344F]"
                      } border-[#D5B893]`
                }`}
              >
                <ChevronLeft className="h-5 w-5" />
              </Button>
              {paginationValues.map((value) =>
                typeof value === "string" ? (
                  <span
                    key={value + effectivePage}
                    className={`px-2 text-sm ${
                      isDarkMode ? "text-[#D5B893]" : "text-[#617891]"
                    }`}
                  >
                    ...
                  </span>
                ) : (
                  <Button
                    key={value}
                    variant="outline"
                    onClick={() => handlePageChange(value)}
                    className={`h-12 min-w-[3rem] rounded-2xl border-2 transition-colors duration-500 ${
                      value === effectivePage
                        ? `${
                            isDarkMode
                              ? "border-[#D5B893] bg-[#D5B893] text-[#1a1a1a]"
                              : "border-[#25344F] bg-[#25344F] text-white"
                          }`
                        : `${
                            isDarkMode
                              ? "border-[#555555] bg-[#3a3a3a] text-[#D5B893]"
                              : "border-[#E5E5E5] bg-white text-[#25344F]"
                          }`
                    }`}
                  >
                    {value}
                  </Button>
                )
              )}
              <Button
                variant="outline"
                onClick={() => handlePageChange(effectivePage + 1)}
                disabled={effectivePage === totalPages}
                className={`h-12 min-w-[3rem] rounded-2xl border-2 transition-colors duration-500 ${
                  effectivePage === totalPages
                    ? "border-[#D5D5D5] bg-white text-[#9ca3af]"
                    : `${
                        isDarkMode ? "bg-[#3a3a3a] text-[#D5B893]" : "bg-white text-[#25344F]"
                      } border-[#D5B893]`
                }`}
              >
                <ChevronRight className="h-5 w-5" />
              </Button>
            </div>
          )}
        </div>
      </section>
    </div>
  );
}

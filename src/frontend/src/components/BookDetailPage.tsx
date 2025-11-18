import { useEffect, useMemo, useState } from "react";
import { useNavigate, useParams } from "react-router-dom";
import { Home, Moon, Sun } from "lucide-react";

import { Button } from "./ui/button";
import { ScrollArea } from "./ui/scroll-area";
import { ImageWithFallback } from "../figma/ImageWithFallback";
import { usePersistentDarkMode } from "../hooks/usePersistentDarkMode";
import { getBookById, getBooks } from "../services/bookService";
import { type Book } from "../types/book";

export function BookDetailPage() {
  const navigate = useNavigate();
  const { id } = useParams<{ id: string }>();
  const { isDarkMode, setIsDarkMode } = usePersistentDarkMode();

  const [book, setBook] = useState<Book | null>(null);
  const [recommendedBooks, setRecommendedBooks] = useState<Book[]>([]);
  const [isLoading, setIsLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    if (!id) {
      setError("Book ID is missing.");
      setIsLoading(false);
      return;
    }

    let isMounted = true;
    setIsLoading(true);
    setError(null);

    const fetchData = async () => {
      try {
        const [bookData, recommendationData] = await Promise.all([
          getBookById(id),
          getBooks(1, 10),
        ]);

        if (!isMounted) {
          return;
        }

        setBook(bookData);
        const recommendations = recommendationData.data
          .filter((item) => item.id !== id)
          .slice(0, 5);
        setRecommendedBooks(recommendations);
      } catch (err) {
        if (!isMounted) {
          return;
        }
        setError(err instanceof Error ? err.message : "Failed to load book.");
        setBook(null);
        setRecommendedBooks([]);
      } finally {
        if (isMounted) {
          setIsLoading(false);
        }
      }
    };

    fetchData();

    return () => {
      isMounted = false;
    };
  }, [id]);

  const backgroundClass = isDarkMode ? "bg-[#1a1a1a]" : "bg-[#f8fafc]";
  const cardBackground = isDarkMode ? "bg-[#2d2d2d]" : "bg-white";
  const titleColor = isDarkMode ? "text-[#D5B893]" : "text-[#25344F]";

  const placeholderParagraphs = useMemo(() => {
    if (!book) {
      return [];
    }

    return [
      `The manuscript for "${book.title}" is stored in ${book.textFile}.`,
      "Use the backend text endpoint (coming soon) to stream the full narrative into this scrollable area. Once connected, each paragraph from the source file will render here automatically.",
      "Until then, this placeholder preserves spacing, typography, and the reading experience expected by the UI specification.",
    ];
  }, [book]);

  if (isLoading) {
    return (
      <div className={`min-h-screen ${backgroundClass} transition-colors duration-300`}>
        <div className="flex min-h-screen items-center justify-center text-[#617891]">
          Loading book...
        </div>
      </div>
    );
  }

  if (error || !book) {
    return (
      <div className={`min-h-screen ${backgroundClass} transition-colors duration-300`}>
        <div className="flex min-h-screen items-center justify-center">
          <div className="rounded-2xl border border-[#632024] bg-[#632024]/10 p-6 text-[#632024]">
            {error ?? "Book not found."}
          </div>
        </div>
      </div>
    );
  }

  return (
    <div className={`min-h-screen ${backgroundClass} transition-colors duration-300`}>
      <header
        className={`sticky top-0 z-50 border-b transition-colors duration-300 ${
          isDarkMode ? "border-[#404040] bg-[#2d2d2d]" : "border-[#e5e5e5] bg-white"
        }`}
      >
        <div className="mx-auto flex max-w-6xl items-center justify-between px-4 py-4 sm:px-6 lg:px-8">
          <Button
            variant="ghost"
            className={`gap-2 rounded-full px-4 py-2 text-sm font-medium ${
              isDarkMode ? "text-[#D5B893]" : "text-[#25344F]"
            }`}
            onClick={() => navigate("/")}
          >
            <Home className="h-5 w-5" />
            Home
          </Button>
          <div className="flex items-center gap-3">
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
      </header>

      <main className="mx-auto max-w-6xl px-4 py-12 sm:px-6 lg:px-8">
        <div className="grid grid-cols-1 gap-8 lg:grid-cols-3">
          <div className="space-y-4 lg:col-span-1 lg:sticky lg:top-24">
            <div className="aspect-[2/3] overflow-hidden rounded-lg bg-white shadow-2xl">
              <ImageWithFallback
                src={book.coverFile}
                alt={book.title}
                className="h-full w-full rounded-lg object-cover"
              />
            </div>
            <div
              className="rounded-lg p-4 shadow-lg transition-colors duration-300"
              style={{ backgroundColor: isDarkMode ? "#2d2d2d" : "white" }}
            >
              <p
                className="mb-2 text-sm transition-colors duration-300"
                style={{ color: isDarkMode ? "#9ca3af" : "#617891" }}
              >
                Title
              </p>
              <h3
                className="transition-colors duration-300"
                style={{ color: isDarkMode ? "#D5B893" : "#25344F" }}
              >
                {book.title}
              </h3>
            </div>
          </div>

          <div
            className={`rounded-lg p-6 shadow-lg transition-colors duration-300 lg:col-span-2 ${cardBackground}`}
          >
            <div
              className={`mb-6 border-b pb-4 ${
                isDarkMode ? "border-[#404040]" : "border-[#e5e5e5]"
              }`}
            >
              <h2 className={titleColor}>Content</h2>
            </div>
            <ScrollArea className="h-[600px] pr-4">
              <div
                className={`space-y-6 text-justify ${
                  isDarkMode ? "text-[#d1d5db]" : "text-[#374151]"
                }`}
              >
                {placeholderParagraphs.map((paragraph, index) => (
                  <p key={index} className="leading-relaxed">
                    {paragraph}
                  </p>
                ))}
              </div>
            </ScrollArea>
          </div>
        </div>

        <section className="mt-16">
          <h2 className={`mb-6 ${titleColor}`}>Recommended Books</h2>
          <div className="grid grid-cols-2 gap-6 md:grid-cols-3 lg:grid-cols-5">
            {recommendedBooks.map((recBook) => (
              <button
                key={recBook.id}
                type="button"
                onClick={() => {
                  navigate(`/book/${recBook.id}`);
                  window.scrollTo(0, 0);
                }}
                className={`rounded-2xl p-4 shadow-md transition-colors duration-300 hover:scale-105 ${
                  isDarkMode ? "bg-[#2d2d2d]" : "bg-[#f9fafb]"
                }`}
                style={{
                  transitionProperty: "transform, background-color, color, border-color",
                }}
              >
                <div className="aspect-[2/3] overflow-hidden rounded-lg shadow-md">
                  <ImageWithFallback
                    src={recBook.coverFile}
                    alt={recBook.title}
                    className="h-full w-full rounded-lg object-cover"
                  />
                </div>
                <div className="mt-3 text-left">
                  <h3
                    className="line-clamp-2 font-semibold transition-colors duration-300"
                    style={{ color: isDarkMode ? "#D5B893" : "#25344F" }}
                  >
                    {recBook.title}
                  </h3>
                  <p
                    className="text-sm transition-colors duration-300"
                    style={{ color: isDarkMode ? "#9ca3af" : "#617891" }}
                  >
                    {recBook.similarity}% Match
                  </p>
                </div>
              </button>
            ))}
          </div>
        </section>
      </main>
    </div>
  );
}

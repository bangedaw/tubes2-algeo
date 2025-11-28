// src/frontend/src/components/BookDetailPage.tsx

import { useEffect, useState } from "react";
import { useParams, useNavigate } from "react-router-dom";
import { getBookById } from "../services/bookService";
import { getRecommendations, type SearchResultItem } from "../services/searchService";
import { ImageWithFallback } from "../figma/ImageWithFallback";
// import { Button } from "./ui/button";
import { ArrowLeft } from "lucide-react";
import type { Book } from "../types/book";

export function BookDetailPage() {
  const { id } = useParams<{ id: string }>();
  const navigate = useNavigate();
  
  const [book, setBook] = useState<Book | null>(null);
  const [recommendations, setRecommendations] = useState<SearchResultItem[]>([]);
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    if (!id) return;
    setLoading(true);
    window.scrollTo(0,0);

    Promise.all([
        getBookById(id),
        getRecommendations(id, 5)
    ]).then(([bookData, recData]) => {
        setBook(bookData);
        setRecommendations(recData);
    }).catch(console.error)
      .finally(() => setLoading(false));
  }, [id]);

  if (loading) return <div className="text-center py-20">Loading artifact...</div>;
  if (!book) return <div>Book not found</div>;

  return (
    <div className="min-h-screen text-white pb-20">
        {/* Navbar */}
        <nav className="p-6 border-b border-white/10">
            <button onClick={() => navigate("/")} className="flex items-center gap-2 text-white hover:text-[#ff4500] transition-colors">
                <ArrowLeft className="w-4 h-4"/> Back
            </button>
        </nav>

        <div className="max-w-6xl mx-auto px-6 mt-10 grid lg:grid-cols-12 gap-10">
            {/* Cover */}
            <div className="lg:col-span-4">
                <div className="aspect-[2/3] rounded-xl overflow-hidden shadow-2xl">
                    <ImageWithFallback src={`http://localhost:8080/covers/${book.coverFile}`} className="w-full h-full object-cover"/>
                </div>
            </div>

            {/* Info */}
            <div className="lg:col-span-8 space-y-6">
                <h1 className="text-5xl font-bold font-serif">{book.title}</h1>
                <div className="p-6 bg-white/5 rounded-xl border border-white/10 h-64 overflow-y-auto font-serif text-lg leading-relaxed text-white/80">
                    <p>Lorem ipsum content placeholder for {book.textFile}...</p>
                </div>

                {/* Recommendations */}
                <div className="pt-10">
                    <h3 className="text-2xl font-serif mb-4 border-l-4 border-[#ff4500] pl-4">Related Artifacts</h3>
                    <div className="grid grid-cols-2 sm:grid-cols-4 gap-4">
                        {recommendations.map(rec => (
                            <div key={rec.book.id} onClick={() => navigate(`/book/${rec.book.id}`)} className="cursor-pointer group">
                                <div className="aspect-[2/3] rounded-lg overflow-hidden relative">
                                    <ImageWithFallback src={`http://localhost:8080/covers/${rec.book.coverFile}`} className="w-full h-full object-cover"/>
                                    <div className="absolute bottom-0 w-full bg-black/80 text-center text-xs py-1 text-[#ff4500]">
                                        {rec.similarity.toFixed(1)}% Match
                                    </div>
                                </div>
                                <p className="mt-2 text-sm truncate group-hover:text-[#ff4500]">{rec.book.title}</p>
                            </div>
                        ))}
                    </div>
                </div>
            </div>
        </div>
    </div>
  );
}
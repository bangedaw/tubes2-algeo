import { useEffect, useState } from "react";
import { useParams, useNavigate } from "react-router-dom";
import { getBookById } from "../services/bookService";
import { getRecommendations, type SearchResultItem } from "../services/searchService";
import { ImageWithFallback } from "../figma/ImageWithFallback";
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
    // eslint-disable-next-line react-hooks/set-state-in-effect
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

  if (loading) return (
    <div className="min-h-screen flex items-center justify-center text-white/50">
        <div className="flex flex-col items-center gap-4">
            <div className="w-8 h-8 border-2 border-[#ff4500] border-t-transparent rounded-full animate-spin"></div>
            Loading artifact details...
        </div>
    </div>
  );
  
  if (!book) return <div className="text-center py-20 text-white">Artifact not found</div>;

  return (
    <div className="min-h-screen text-white pb-20">
        {/* Navbar */}
        <nav className="p-6 border-b border-white/5 bg-background/50 backdrop-blur-md sticky top-0 z-50">
            <div className="max-w-6xl mx-auto">
                <button 
                    onClick={() => navigate("/")} 
                    className="flex items-center gap-2 text-white/70 hover:text-[#ff4500] transition-colors"
                >
                    <ArrowLeft className="w-4 h-4"/> Back to Archives
                </button>
            </div>
        </nav>

        <div className="max-w-6xl mx-auto px-6 mt-10 grid lg:grid-cols-12 gap-10">
            {/* Cover */}
            <div className="lg:col-span-4">
                <div className="aspect-[2/3] rounded-xl overflow-hidden shadow-2xl border border-white/10 sticky top-24">
                    {/* Menggunakan URL dari service (ASSET_BASE_URL + filename) */}
                    <ImageWithFallback
                        src={book.coverFile}
                        alt={book.title}
                        className="w-full h-full object-cover transition-transform group-hover:scale-110"
                        />
                </div>
            </div>

            {/* Info */}
            <div className="lg:col-span-8 space-y-8">
                <div>
                    <h1 className="text-4xl md:text-5xl font-bold font-serif leading-tight">{book.title}</h1>
                    <div className="mt-4 flex gap-3 text-sm text-white/40 font-mono">
                        <span>ID: {book.id}</span>
                        <span>•</span>
                        <span>File: {book.textFile}</span>
                    </div>
                </div>

                <div className="space-y-4">
                    <h3 className="text-xl font-serif text-[#ff4500]">Book Content</h3>
                    <div className="p-6 bg-white/5 rounded-xl border border-white/10 h-80 overflow-y-auto font-serif text-lg leading-relaxed text-white/80 scrollbar-thin scrollbar-thumb-white/20 scrollbar-track-transparent">
                        {/* Di sini nanti bisa fetch isi text file jika diperlukan */}
                        <p>
                            Content preview for <strong>{book.title}</strong> is available in the archive file: 
                            <span className="font-mono text-[#ff4500] ml-2">{book.textFile}</span>.
                        </p>
                        <p className="mt-4 text-white/50 text-base">
                            Lorem ipsum dolor sit amet, consectetur adipiscing elit. Sed do eiusmod tempor incididunt ut labore et dolore magna aliqua. 
                            Ut enim ad minim veniam, quis nostrud exercitation ullamco laboris nisi ut aliquip ex ea commodo consequat.
                        </p>
                    </div>
                </div>

                {/* Recommendations */}
                <div className="pt-8 border-t border-white/10">
                    <h3 className="text-2xl font-serif mb-6 border-l-4 border-[#ff4500] pl-4">Related Artifacts</h3>
                    {recommendations.length > 0 ? (
                        <div className="grid grid-cols-2 sm:grid-cols-4 gap-4">
                            {recommendations.map(rec => (
                                <div 
                                    key={rec.book.id} 
                                    onClick={() => navigate(`/book/${rec.book.id}`)} 
                                    className="cursor-pointer group"
                                >
                                    <div className="aspect-[2/3] rounded-lg overflow-hidden relative border border-white/5">
                                        <ImageWithFallback 
                                            src={rec.book.coverFile} 
                                            className="w-full h-full object-cover transition-transform group-hover:scale-105"
                                            alt={rec.book.title}
                                        />
                                        <div className="absolute bottom-0 w-full bg-gradient-to-t from-black to-transparent pt-8 pb-2 px-2">
                                            <div className="text-center text-xs font-bold text-[#ff4500] bg-black/60 backdrop-blur-sm rounded py-1">
                                                {rec.similarity.toFixed(1)}% Match
                                            </div>
                                        </div>
                                    </div>
                                    <p className="mt-2 text-sm font-medium truncate group-hover:text-[#ff4500] transition-colors">
                                        {rec.book.title}
                                    </p>
                                </div>
                            ))}
                        </div>
                    ) : (
                        <p className="text-white/40 italic">No similar artifacts found.</p>
                    )}
                </div>
            </div>
        </div>
    </div>
  );
}
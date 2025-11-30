import { useEffect, useState } from "react";
import { useParams, useNavigate } from "react-router-dom";
import { getBookById } from "../services/bookService";
import { getRecommendations, type SearchResultItem } from "../services/searchService";
import { ImageWithFallback } from "../figma/ImageWithFallback";
import { ArrowLeft, FileText } from "lucide-react";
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
            {/* Cover Section */}
            <div className="lg:col-span-4">
                <div className="aspect-[2/3] rounded-xl overflow-hidden shadow-2xl border border-white/10 sticky top-24 bg-white/5">
                    <ImageWithFallback 
                        src={book.coverFile} 
                        className="w-full h-full object-cover"
                        alt={book.title}
                    />
                </div>
            </div>

            {/* Content Section */}
            <div className="lg:col-span-8 space-y-8">
                <div>
                    <h1 className="text-4xl md:text-5xl font-bold font-serif leading-tight text-white">{book.title}</h1>
                    <div className="mt-4 flex gap-3 text-sm text-white/40 font-mono">
                        <span>ID: {book.id}</span>
                        <span>•</span>
                        <span>Source: {book.textFile}</span>
                    </div>
                </div>

                <div className="space-y-4">
                    <h3 className="text-xl font-serif text-[#ff4500]">Artifact Content</h3>
                    {/* Render content file text */}
                    <div className="p-6 bg-white/5 rounded-xl border border-white/10 h-[500px] overflow-y-auto scrollbar-thin scrollbar-thumb-white/20 scrollbar-track-transparent shadow-inner">
                        {book.content ? (
                            <pre className="font-serif text-lg leading-relaxed text-white/80 whitespace-pre-wrap font-sans text-justify">
                                {book.content}
                            </pre>
                        ) : (
                            <div className="flex flex-col items-center justify-center h-full text-white/30 italic gap-2">
                                <FileText className="w-8 h-8 opacity-50"/>
                                <span>Content not available or failed to load.</span>
                            </div>
                        )}
                    </div>
                </div>

                {/* Recommendations Section */}
                <div className="pt-8 border-t border-white/10">
                    <h3 className="text-2xl font-serif mb-6 border-l-4 border-[#ff4500] pl-4 text-white">Related Artifacts</h3>
                    {recommendations.length > 0 ? (
                        <div className="grid grid-cols-2 sm:grid-cols-4 gap-4">
                            {recommendations.map(rec => (
                                <div 
                                    key={rec.book.id} 
                                    onClick={() => navigate(`/book/${rec.book.id}`)} 
                                    className="cursor-pointer group flex flex-col h-full"
                                >
                                    {/* Cover Recommendations */}
                                    <div className="aspect-[2/3] rounded-lg overflow-hidden relative border border-white/5 shadow-lg group-hover:border-[#ff4500]/50 transition-colors">
                                        <ImageWithFallback 
                                            src={rec.book.coverFile} 
                                            className="w-full h-full object-cover transition-transform duration-500 group-hover:scale-110"
                                            alt={rec.book.title}
                                        />
                                    </div>
                                    
                                    {/* Info Recommendations (Same style as HomePage) */}
                                    <div className="mt-3 flex items-start justify-between gap-2">
                                        <p className="text-sm font-medium text-white/90 truncate group-hover:text-[#ff4500] transition-colors font-serif flex-1" title={rec.book.title}>
                                            {rec.book.title}
                                        </p>
                                        <div className="shrink-0 text-[10px] font-bold text-[#ff4500] border border-[#ff4500] rounded-full px-2 py-0.5 bg-[#ff4500]/5 shadow-[0_0_10px_rgba(255,69,0,0.1)]">
                                            {rec.similarity.toFixed(1)}%
                                        </div>
                                    </div>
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
import { useEffect, useState } from "react";
import { useParams, useNavigate } from "react-router-dom";
import { getBookById } from "../services/bookService";
import { getRecommendations, type SearchResultItem } from "../services/searchService";
import { ImageWithFallback } from "../figma/ImageWithFallback";
import { ArrowLeft, Search, FileText } from "lucide-react";
import type { Book } from "../types/book";

export function BookDetailPage() {
  const { id } = useParams<{ id: string }>();
  const navigate = useNavigate();
  
  const [book, setBook] = useState<Book | null>(null);
  const [recommendations, setRecommendations] = useState<SearchResultItem[]>([]);
  const [loading, setLoading] = useState(true);
  
  const [navSearchQuery, setNavSearchQuery] = useState("");

  useEffect(() => {
    if (!id) return;
    // eslint-disable-next-line react-hooks/set-state-in-effect
    setLoading(true);
    window.scrollTo(0, 0);

    Promise.all([
        getBookById(id),
        getRecommendations(id, 5)
    ]).then(([bookData, recData]) => {
        setBook(bookData);
        setRecommendations(recData);
    }).catch(console.error)
      .finally(() => setLoading(false));
  }, [id]);

  const handleNavSearch = (e: React.FormEvent) => {
      e.preventDefault();
      if (navSearchQuery.trim()) {
          navigate(`/?q=${encodeURIComponent(navSearchQuery)}`);
      }
  };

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
        {/* Navbar Sticky */}
        <nav className="sticky top-0 z-50 bg-[#0a0a0a]/90 backdrop-blur-xl border-b border-white/5 py-4 px-6 shadow-md">
            <div className="max-w-7xl mx-auto flex items-center justify-between gap-4">
                <button 
                    onClick={() => navigate("/")} 
                    className="flex items-center gap-2 text-white/70 hover:text-[#ff4500] transition-colors shrink-0"
                >
                    <ArrowLeft className="w-5 h-5"/> 
                    <span className="hidden sm:inline">Back to Archives</span>
                </button>

                <form onSubmit={handleNavSearch} className="flex-1 max-w-md relative group">
                    <Search className="absolute left-3 top-1/2 -translate-y-1/2 w-4 h-4 text-white/40 group-focus-within:text-[#ff4500] transition-colors" />
                    <input 
                        type="text" 
                        value={navSearchQuery}
                        onChange={(e) => setNavSearchQuery(e.target.value)}
                        placeholder="Search another artifact..."
                        className="w-full bg-black/40 border border-white/10 rounded-full py-2 pl-10 pr-4 text-sm text-white placeholder:text-white/30 focus:outline-none focus:border-[#ff4500]/50 transition-all"
                    />
                </form>
            </div>
        </nav>

        {/* Main Content Container */}
        <div className="max-w-7xl mx-auto px-6 mt-10">
            
            {/* --- TOP SECTION: Split Layout (Cover Left, Content Right) --- */}
            <div className="grid lg:grid-cols-12 gap-10 mb-16">
                
                {/* Left Column: Cover + Metadata (Moved Here) */}
                <div className="lg:col-span-4">
                    <div className="aspect-[2/3] rounded-xl overflow-hidden shadow-2xl border border-white/10 sticky top-24 bg-white/5">
                        <ImageWithFallback 
                            src={book.coverFile} 
                            className="w-full h-full object-cover"
                            alt={book.title}
                        />
                    </div>
                    
                    {/* REVISI: Metadata ID & Source dipindah ke sini */}
                    <div className="mt-4 flex justify-center gap-3 text-sm text-white/40 font-mono">
                        <span>ID: {book.id}</span>
                        <span>•</span>
                        <span>Source: {book.textFile}</span>
                    </div>
                </div>

                {/* Right Column: Title, Content Box */}
                <div className="lg:col-span-8 flex flex-col h-full">
                    <div className="mb-3">
                        <h1 className="text-4xl md:text-5xl font-bold font-serif leading-tight text-white mb-3">{book.title}</h1>
                        {/* Metadata ID dihapus dari sini */}
                    </div>

                    <div className="flex-1 flex flex-col gap-3">
                        <h3 className="text-xl font-serif text-[#ff4500]">Artifact Content</h3>
                        
                        {/* REVISI: Konten Buku menggunakan kode yang Anda minta */}
                        <div className="p-6 bg-white/5 rounded-xl border border-white/10 h-[500px] overflow-y-auto shadow-inner [scrollbar-width:thin] [scrollbar-color:rgba(255,255,255,0.2)_transparent] [&::-webkit-scrollbar]:w-2 [&::-webkit-scrollbar-track]:bg-transparent [&::-webkit-scrollbar-thumb]:bg-white/20 [&::-webkit-scrollbar-thumb]:rounded-full">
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
                </div>
            </div>

            {/* --- BOTTOM SECTION: Related Artifacts (Full Width) --- */}
            <div className="border-t border-white/10 pt-10">
                <h3 className="text-3xl font-serif mb-8 border-l-4 border-[#ff4500] pl-4 text-white">Related Artifacts</h3>
                
                {recommendations.length > 0 ? (
                    <div className="grid grid-cols-2 md:grid-cols-3 lg:grid-cols-5 gap-6">
                        {recommendations.map(rec => (
                            <div 
                                key={rec.book.id} 
                                onClick={() => navigate(`/book/${rec.book.id}`)} 
                                className="cursor-pointer group flex flex-col h-full"
                            >
                                <div className="aspect-[2/3] rounded-lg overflow-hidden relative border border-white/5 shadow-lg group-hover:border-[#ff4500]/50 transition-colors">
                                    <ImageWithFallback 
                                        src={rec.book.coverFile} 
                                        className="w-full h-full object-cover transition-transform duration-500 group-hover:scale-110"
                                        alt={rec.book.title}
                                    />
                                </div>
                                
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
                    <div className="py-10 text-center border border-dashed border-white/10 rounded-xl bg-white/5">
                        <p className="text-white/40 italic">No similar artifacts found in the database.</p>
                    </div>
                )}
            </div>

        </div>
    </div>
  );
}

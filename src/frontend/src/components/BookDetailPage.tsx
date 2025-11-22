import { useEffect, useMemo, useState } from "react";
import { useNavigate, useParams } from "react-router-dom";
import { ArrowLeft, Star, Share2, BookOpen } from "lucide-react";
import { Button } from "./ui/button";
import { ScrollArea } from "./ui/scroll-area";
import { ImageWithFallback } from "../figma/ImageWithFallback";
import { getBookById, getBooks } from "../services/bookService";
import { type Book } from "../types/book";

export function BookDetailPage() {
  const navigate = useNavigate();
  const { id } = useParams<{ id: string }>();
  const [book, setBook] = useState<Book | null>(null);
  const [relatedBooks, setRelatedBooks] = useState<Book[]>([]);
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    if (!id) return;
    window.scrollTo(0,0);
    setLoading(true);
    
    // Simulasi fetch data
    Promise.all([getBookById(id), getBooks(1, 5)])
      .then(([bookData, relatedData]) => {
        setBook(bookData);
        setRelatedBooks(relatedData.data.filter(b => b.id !== id));
      })
      .catch(console.error)
      .finally(() => setLoading(false));
  }, [id]);

  // Placeholder Text
  const content = useMemo(() => book ? Array(5).fill(`Content from ${book.textFile}. This is a placeholder text to demonstrate the reading layout. The actual content will be streamed here.`) : [], [book]);

  if (loading) return <div className="min-h-screen flex items-center justify-center text-[#ff4500]">Loading artifact...</div>;
  if (!book) return <div className="min-h-screen flex items-center justify-center text-white">Book not found.</div>;

  return (
    <div className="min-h-screen text-white pb-20">
        {/* Navbar Simple */}
        <nav className="sticky top-0 z-50 px-6 py-4 bg-[#050101]/80 backdrop-blur-md border-b border-white/5">
            <div className="max-w-7xl mx-auto flex items-center">
                <Button variant="ghost" onClick={() => navigate("/")} className="text-white/60 hover:text-white hover:bg-white/5 gap-2">
                    <ArrowLeft className="w-4 h-4" /> Back to Library
                </Button>
            </div>
        </nav>

        <div className="max-w-7xl mx-auto px-6 mt-10">
            <div className="grid lg:grid-cols-12 gap-12">
                
                {/* LEFT: Cover Image & Actions */}
                <div className="lg:col-span-4 space-y-8">
                    <div className="relative group">
                        {/* Glow Effect */}
                        <div className="absolute -inset-1 bg-gradient-to-b from-[#ff4500] to-[#5c0404] rounded-2xl blur-xl opacity-30 group-hover:opacity-50 transition-opacity duration-500" />
                        
                        <div className="relative aspect-[2/3] rounded-xl overflow-hidden border border-white/10 shadow-2xl">
                            <ImageWithFallback src={book.coverFile} className="w-full h-full object-cover" />
                        </div>
                    </div>

                    <div className="flex gap-4">
                        <Button className="flex-1 blood-button h-12 text-lg">
                            <BookOpen className="w-5 h-5 mr-2" /> Read Now
                        </Button>
                        <Button variant="outline" className="w-12 h-12 p-0 border-white/20 text-white hover:bg-white/10 hover:border-[#ff4500]">
                            <Share2 className="w-5 h-5" />
                        </Button>
                    </div>
                </div>

                {/* RIGHT: Metadata & Content */}
                <div className="lg:col-span-8">
                    <div className="space-y-4 mb-8">
                        <span className="inline-block px-3 py-1 rounded-full bg-[#ff4500]/10 text-[#ff4500] text-xs font-bold tracking-wider border border-[#ff4500]/20">
                            EIGEN COLLECTION
                        </span>
                        <h1 className="text-5xl md:text-6xl font-bold leading-tight text-transparent bg-clip-text bg-gradient-to-r from-white via-white to-white/50">
                            {book.title}
                        </h1>
                        <div className="flex items-center gap-4 text-white/60">
                            <div className="flex items-center gap-1 text-yellow-500">
                                <Star className="w-4 h-4 fill-current" />
                                <span className="text-white font-medium">4.8</span>
                            </div>
                            <span>•</span>
                            <span>2025 Edition</span>
                            <span>•</span>
                            <span>English</span>
                        </div>
                    </div>

                    {/* Content Reader (Glass Panel) */}
                    <div className="glass-panel rounded-2xl p-8 h-[500px] relative overflow-hidden">
                        <div className="absolute top-0 left-0 w-full h-20 bg-gradient-to-b from-[#050101]/10 to-transparent pointer-events-none z-10" />
                        <ScrollArea className="h-full pr-6">
                            <div className="space-y-6 text-lg leading-relaxed text-white/80 font-serif">
                                {content.map((p, i) => (
                                    <p key={i} className="first-letter:text-5xl first-letter:font-bold first-letter:text-[#ff4500] first-letter:mr-3 first-letter:float-left">
                                        {p}
                                    </p>
                                ))}
                            </div>
                        </ScrollArea>
                        <div className="absolute bottom-0 left-0 w-full h-32 bg-gradient-to-t from-[#050101]/20 to-transparent pointer-events-none z-10" />
                    </div>

                    {/* Similar Books */}
                    <div className="mt-16">
                        <h3 className="text-2xl mb-6 border-l-4 border-[#ff4500] pl-4">Similar Artifacts</h3>
                        <div className="grid grid-cols-2 sm:grid-cols-4 gap-4">
                            {relatedBooks.slice(0,4).map(b => (
                                <div key={b.id} onClick={() => navigate(`/book/${b.id}`)} className="cursor-pointer group">
                                    <div className="aspect-[2/3] rounded-lg overflow-hidden opacity-70 group-hover:opacity-100 transition-opacity border border-transparent group-hover:border-[#ff4500]/50">
                                        <ImageWithFallback src={b.coverFile} className="w-full h-full object-cover" />
                                    </div>
                                    <p className="mt-2 text-sm text-white/60 truncate group-hover:text-[#ff4500]">{b.title}</p>
                                </div>
                            ))}
                        </div>
                    </div>
                </div>
            </div>
        </div>
    </div>
  );
}
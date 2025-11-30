import { Heart } from "lucide-react";
import { useEffect, useState } from "react";

export function Footer() {
  const [isVisible, setIsVisible] = useState(false);

  useEffect(() => {
    const handleScroll = () => {
      const windowHeight = window.innerHeight;
      const documentHeight = document.documentElement.scrollHeight;
      const scrollTop = window.scrollY || document.documentElement.scrollTop;
      
      const isAtBottom = windowHeight + scrollTop >= documentHeight - 100;
      setIsVisible(isAtBottom);
    };

    window.addEventListener('scroll', handleScroll);
    handleScroll();
    
    return () => window.removeEventListener('scroll', handleScroll);
  }, []);

  return (
    <footer 
      className={`fixed bottom-0 left-0 right-0 border-t border-white/10 bg-black/60 backdrop-blur-xl z-40 transition-transform duration-300 ${
        isVisible ? 'translate-y-0' : 'translate-y-full'
      }`}
    >
      <div className="max-w-7xl mx-auto px-6 py-4">
        <div className="flex flex-col md:flex-row justify-between items-center gap-2">
          <p className="text-sm text-white/40 text-center md:text-left">
            © {new Date().getFullYear()} LunarShelf. All rights reserved.
          </p>
          
          <div className="flex items-center gap-2 text-sm text-white/60">
            <span>Made with</span>
            <Heart className="w-4 h-4 text-[#ff4500] fill-[#ff4500] animate-pulse" />
            <span>by</span>
            <span className="font-semibold text-[#ff4500] font-mono">
              BoelanGoesonk
            </span>
          </div>
        </div>
      </div>
    </footer>
  );
}
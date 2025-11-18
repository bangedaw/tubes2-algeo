import { ArrowLeft, BookOpen, Star } from "lucide-react";
import { Button } from "./ui/button";
import { Badge } from "./ui/badge";
import { ImageWithFallback } from "../figma/ImageWithFallback";

interface BookDetailsPageProps {
  onBack: () => void;
}

export function BookDetailsPage({ onBack }: BookDetailsPageProps) {
  return (
    <div className="min-h-screen bg-white">
      {/* Header */}
      <div className="px-4 py-6" style={{ backgroundColor: "#25344F" }}>
        <Button
          variant="ghost"
          onClick={onBack}
          className="text-white hover:bg-white/10 mb-4"
        >
          <ArrowLeft className="w-5 h-5 mr-2" />
          Back to Library
        </Button>
      </div>

      {/* Book Details */}
      <div className="max-w-6xl mx-auto px-4 py-12">
        <div className="grid md:grid-cols-2 gap-12">
          {/* Book Cover */}
          <div className="flex justify-center">
            <div className="w-full max-w-md aspect-2/3 rounded-lg overflow-hidden shadow-2xl">
              <ImageWithFallback
                src="https://images.unsplash.com/photo-1553484771-371a605b060b?crop=entropy&cs=tinysrgb&fit=max&fm=jpg&ixid=M3w3Nzg4Nzd8MHwxfHNlYXJjaHwxfHxidXNpbmVzcyUyMGJvb2t8ZW58MXx8fHwxNzYzMzIxMTczfDA&ixlib=rb-4.1.0&q=80&w=1080"
                alt="Book cover"
                className="w-full h-full object-cover"
              />
            </div>
          </div>

          {/* Book Info */}
          <div className="flex flex-col justify-center">
            <Badge
              className="w-fit mb-4"
              style={{ backgroundColor: "#D5B893", color: "#25344F" }}
            >
              Business
            </Badge>
            
            <h1 className="mb-4" style={{ color: "#25344F" }}>
              The Psychology of Money
            </h1>
            
            <p className="text-xl mb-6" style={{ color: "#617891" }}>
              95% Match {/* Placeholder - implement algorithm later */}
            </p>

            <div className="flex items-center gap-2 mb-6">
              {[1, 2, 3, 4, 5].map((star) => (
                <Star
                  key={star}
                  className="w-5 h-5 fill-yellow-400 text-yellow-400"
                />
              ))}
              <span className="ml-2" style={{ color: "#617891" }}>
                4.8 (2,456 reviews)
              </span>
            </div>

            <p className="mb-8 leading-relaxed" style={{ color: "#6F4D38" }}>
              Doing well with money isn't necessarily about what you know. It's
              about how you behave. And behavior is hard to teach, even to
              really smart people. Money—investing, personal finance, and
              business decisions—is typically taught as a math-based field,
              where data and formulas tell us exactly what to do. But in the
              real world people don't make financial decisions on a spreadsheet.
              They make them at the dinner table, or in a meeting room, where
              personal history, your own unique view of the world, ego, pride,
              marketing, and odd incentives are scrambled together.
            </p>

            <div className="flex gap-4">
              <Button
                className="flex-1"
                style={{ backgroundColor: "#25344F" }}
              >
                <BookOpen className="w-5 h-5 mr-2" />
                Read Now
              </Button>
              <Button
                variant="outline"
                className="flex-1"
                style={{ borderColor: "#617891", color: "#617891" }}
              >
                Add to Library
              </Button>
            </div>

            {/* Book Details */}
            <div className="mt-8 pt-8 border-t grid grid-cols-2 gap-4">
              <div>
                <p style={{ color: "#617891" }}>Pages</p>
                <p style={{ color: "#25344F" }}>304</p>
              </div>
              <div>
                <p style={{ color: "#617891" }}>Language</p>
                <p style={{ color: "#25344F" }}>English</p>
              </div>
              <div>
                <p style={{ color: "#617891" }}>Publisher</p>
                <p style={{ color: "#25344F" }}>Harriman House</p>
              </div>
              <div>
                <p style={{ color: "#617891" }}>Published</p>
                <p style={{ color: "#25344F" }}>September 2020</p>
              </div>
            </div>
          </div>
        </div>
      </div>
    </div>
  );
}

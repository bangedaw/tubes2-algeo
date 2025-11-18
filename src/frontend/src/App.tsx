import { HashRouter as Router, Routes, Route } from "react-router-dom";
import { HomePage } from "./components/HomePage";
import { BookDetailPage } from "./components/BookDetailPage";
import "./App.css";

export default function App() {
  return (
    <Router>
      <Routes>
        <Route path="/" element={<HomePage />} />
        <Route path="/book/:id" element={<BookDetailPage />} />
      </Routes>
    </Router>
  );
}

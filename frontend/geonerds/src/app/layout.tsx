import type { Metadata } from "next";
import { Inter } from "next/font/google";
import "./globals.css";
import { AuthProvider } from "../context/AuthContext";
import { WebSocketProvider } from "../context/WebSocketContext";
import UsernamePrompt from "../components/UsernamePrompt";
import CompetitiveGuard from "../components/CompetitiveGuard";
import Footer from "../components/Footer";

const inter = Inter({ subsets: ["latin"] });

export const metadata: Metadata = {
  title: "GeoNerds — Geography Quiz Battles",
  description: "Challenge players worldwide in real-time geography quiz battles. Flags, capitals, maps and more.",
};

export default function RootLayout({ children }: { children: React.ReactNode }) {
  return (
    <html lang="en">
      <body className={`${inter.className} antialiased min-h-screen flex flex-col`} style={{ backgroundColor: "var(--bg-primary)", color: "var(--text-primary)" }}>
        <AuthProvider>
          <WebSocketProvider>
            <UsernamePrompt />
            <CompetitiveGuard />
            <div className="flex-1">
              {children}
            </div>
            <Footer />
          </WebSocketProvider>
        </AuthProvider>
      </body>
    </html>
  );
}

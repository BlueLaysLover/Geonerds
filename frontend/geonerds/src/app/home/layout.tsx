import type { Metadata } from "next";
import { Inter } from "next/font/google";
import "./globals.css";

const inter = Inter({ subsets: ["latin"] });

export const metadata: Metadata = {
  title: "GeoNerds",
  description:
    "Challenge players worldwide in fast-paced geography duels and quiz battles. Test your knowledge and climb the global leaderboards!",
  keywords:
    "geography quiz, world map, countries, capitals, flags, geography battle, quiz game",
  viewport: "width=device-width, initial-scale=1",
};

export default function RootLayout({
  children,
}: Readonly<{
  children: React.ReactNode;
}>) {
  return (
    <html lang="en">
      <body className={`${inter.className} antialiased`}>
        <div className="min-h-screen bg-[#2c2e31] text-[#d1d5db]">
          {children}
        </div>
      </body>
    </html>
  );
}

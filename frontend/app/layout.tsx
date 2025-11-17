import type { Metadata } from "next";
import "./globals.css";

export const metadata: Metadata = {
  title: "Agora - Decentralized E-Commerce Platform",
  description: "Shop with cryptocurrency. Fast, secure, decentralized e-commerce.",
  icons: {
    icon: '/agora-high-resolution-logo-only.png',
    shortcut: '/agora-high-resolution-logo-only.png',
    apple: '/agora-high-resolution-logo-only.png',
  },
};

export default function RootLayout({
  children,
}: Readonly<{
  children: React.ReactNode;
}>) {
  return children;
}

import type { Metadata } from "next";
import { Be_Vietnam_Pro, Bricolage_Grotesque } from "next/font/google";

import { AuthProvider } from "@/components/AuthProvider";
import { NotificationsProvider } from "@/components/NotificationsProvider";
import { SiteHeader } from "@/components/SiteHeader";
import { ThemeSync } from "@/components/ThemeSync";
import { UnverifiedEmailBanner } from "@/components/UnverifiedEmailBanner";
import { UsernameGate } from "@/components/UsernameGate";
import { themeScript } from "@/lib/theme";

import "./globals.css";

// next/font serves the files from our own site. Only the Latin files are
// preloaded; the browser fetches the Vietnamese ones when a page needs them.
const beVietnamPro = Be_Vietnam_Pro({
  subsets: ["latin"],
  weight: ["400", "500", "600", "700"],
  display: "swap",
  variable: "--font-be-vietnam-pro",
});

const bricolageGrotesque = Bricolage_Grotesque({
  subsets: ["latin"],
  display: "swap",
  variable: "--font-bricolage-grotesque",
});

export const metadata: Metadata = {
  title: "Friendfold",
  description: "Into the fold of friends.",
  icons: { icon: "/icon.svg" },
};

// Next.js App Router requires a default export from app/layout.tsx.
export default function RootLayout({ children }: LayoutProps<"/">) {
  return (
    <html
      lang="en"
      // themeScript adds data-theme before React starts.
      suppressHydrationWarning
      className={`${beVietnamPro.variable} ${bricolageGrotesque.variable} bg-background text-foreground`}
    >
      <head>
        <script dangerouslySetInnerHTML={{ __html: themeScript }} />
      </head>
      <body className="flex min-h-screen flex-col bg-background font-sans text-foreground antialiased">
        <ThemeSync />
        <AuthProvider>
          <NotificationsProvider>
            <UsernameGate>
              <SiteHeader />
              <UnverifiedEmailBanner />
              {children}
            </UsernameGate>
          </NotificationsProvider>
        </AuthProvider>
      </body>
    </html>
  );
}

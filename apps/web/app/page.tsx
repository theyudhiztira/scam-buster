"use client";

import { useState } from "react";
import { useMutation } from "@tanstack/react-query";
import { Scan, Loader2, ShieldCheck, ArrowDown } from "lucide-react";
import { ResultCard } from "@/components/result-card";
import { FeaturesSection } from "@/components/features-section";
import { HowItWorks } from "@/components/how-it-works";
import { StatsSection } from "@/components/stats-section";
import { FAQSection } from "@/components/faq-section";
import { ScanResult } from "@/types";
import { cn } from "@/lib/utils";

async function postScanUrl(url: string): Promise<ScanResult> {
  const response = await fetch("/api/v1/scan", {
    method: "POST",
    headers: {
      "Content-Type": "application/json",
    },
    body: JSON.stringify({ url }),
  });

  if (!response.ok) {
    const errorData = await response
      .json()
      .catch(() => ({ message: "An unknown error occurred" }));
    throw new Error(errorData.message || "Network response was not ok");
  }

  return response.json();
}

const URL_REGEX =
  /^(https?:\/\/)?([\da-z\.-]+)\.([a-z\.]{2,6})([\/\w \.-]*)*\/?$/;

export default function HomePage() {
  const [url, setUrl] = useState("");
  const [error, setError] = useState<string | null>(null);

  const mutation = useMutation<ScanResult, Error, string>({
    mutationFn: postScanUrl,
    onSuccess: () => {
      setError(null);
      setTimeout(() => {
        document
          .getElementById("results-section")
          ?.scrollIntoView({ behavior: "smooth", block: "center" });
      }, 100);
    },
    onError: (error) => {
      setError(error.message);
    },
  });

  const handleUrlChange = (e: React.ChangeEvent<HTMLInputElement>) => {
    const newUrl = e.target.value;
    setUrl(newUrl);
    if (error) {
      setError(null);
    }
  };

  const handleSubmit = (e: React.FormEvent<HTMLFormElement>) => {
    e.preventDefault();
    if (!url) {
      setError("Link tidak boleh kosong.");
      return;
    }
    if (!URL_REGEX.test(url)) {
      setError("Format link tidak valid. Masukkan link yang benar.");
      return;
    }
    setError(null);
    mutation.mutate(url);
  };

  const scrollToScanner = () => {
    document
      .getElementById("scanner-section")
      ?.scrollIntoView({ behavior: "smooth" });
  };

  return (
    <div className="flex flex-col min-h-screen bg-white">
      <header className="w-full border-b bg-white/80 backdrop-blur-md sticky top-0 z-50 shadow-sm">
        <div className="container mx-auto px-4 py-4 md:py-5 flex items-center justify-between">
          <div className="flex items-center gap-3">
            <div className="flex items-center justify-center w-10 h-10 rounded-full bg-gradient-to-br from-primary-500 to-primary-700 shadow-md">
              <ShieldCheck className="h-6 w-6 text-white" />
            </div>
            <div>
              <h1 className="text-xl md:text-2xl font-bold text-gray-900">
                Scam Buster
              </h1>
              <p className="text-xs text-gray-500 hidden sm:block">
                Lindungi Diri dari Penipuan Online
              </p>
            </div>
          </div>
          <button
            onClick={scrollToScanner}
            className="px-4 md:px-6 py-2 md:py-2.5 bg-primary-600 text-white font-semibold rounded-lg hover:bg-primary-700 transition-colors text-sm md:text-base shadow-md"
          >
            Cek Link Sekarang
          </button>
        </div>
      </header>

      <section className="w-full bg-gradient-to-br from-primary-50 via-white to-primary-50 py-16 md:py-24 relative overflow-hidden">
        <div className="absolute inset-0 bg-grid-pattern opacity-[0.02]" />
        <div className="container mx-auto px-4 max-w-5xl relative z-10">
          <div className="text-center mb-12">
            <div className="inline-flex items-center gap-2 px-4 py-2 bg-primary-100 text-primary-700 rounded-full text-sm font-semibold mb-6 shadow-sm">
              <ShieldCheck className="h-4 w-4" />
              <span>Gratis & Terpercaya</span>
            </div>
            <h1 className="text-4xl md:text-6xl lg:text-7xl font-bold text-gray-900 tracking-tight mb-6">
              Cek Link Sebelum
              <span className="block text-primary-600 mt-2">Di-Klik</span>
            </h1>
            <p className="text-lg md:text-xl lg:text-2xl text-gray-600 max-w-3xl mx-auto leading-relaxed">
              Lindungi diri Anda dari penipuan online, phishing, dan malware.
              Cukup tempel link yang mencurigakan dan kami akan menganalisa
              dalam hitungan detik.
            </p>
          </div>

          <div className="flex justify-center mt-12">
            <button
              onClick={scrollToScanner}
              className="group flex flex-col items-center gap-2 text-primary-600 hover:text-primary-700 transition-colors"
            >
              <span className="text-sm font-semibold">Mulai Sekarang</span>
              <div className="flex items-center justify-center w-12 h-12 rounded-full border-2 border-primary-600 group-hover:border-primary-700 group-hover:bg-primary-50 transition-all animate-bounce">
                <ArrowDown className="h-6 w-6" />
              </div>
            </button>
          </div>
        </div>
      </section>

      <section
        id="scanner-section"
        className="w-full py-16 md:py-20 bg-white scroll-mt-20"
      >
        <div className="container mx-auto px-4 max-w-4xl">
          <div className="text-center mb-10">
            <h2 className="text-3xl md:text-4xl font-bold text-gray-900 mb-4">
              Periksa Link Anda
            </h2>
            <p className="text-lg text-gray-600">
              Masukkan link yang ingin Anda periksa di bawah ini
            </p>
          </div>

          <form onSubmit={handleSubmit} className="mb-8">
            <div className="flex flex-col gap-4">
              <div className="relative">
                <input
                  type="text"
                  value={url}
                  onChange={handleUrlChange}
                  placeholder="Tempel link di sini... (Contoh: https://bit.ly/promo-bank)"
                  className={cn(
                    "w-full rounded-xl border-2 px-6 py-5 text-base md:text-lg focus:ring-4 focus:ring-offset-0 transition-all shadow-sm",
                    error
                      ? "border-danger-500 focus:ring-danger-100 bg-danger-50"
                      : "border-gray-300 focus:ring-primary-100 focus:border-primary-500",
                  )}
                  disabled={mutation.isPending}
                />
                {error && (
                  <p className="mt-3 text-sm md:text-base text-danger-600 font-medium">
                    ⚠️ {error}
                  </p>
                )}
              </div>
              <button
                type="submit"
                className="flex items-center justify-center gap-3 rounded-xl bg-gradient-to-r from-primary-600 to-primary-700 px-8 py-5 text-lg md:text-xl font-bold text-white shadow-lg hover:shadow-xl hover:from-primary-700 hover:to-primary-800 transition-all disabled:cursor-not-allowed disabled:opacity-50 disabled:shadow-none transform hover:scale-[1.02] active:scale-[0.98]"
                disabled={mutation.isPending || !url}
              >
                {mutation.isPending ? (
                  <>
                    <Loader2 className="h-6 w-6 animate-spin" />
                    Sedang Menganalisa...
                  </>
                ) : (
                  <>
                    <Scan className="h-6 w-6" />
                    Periksa Link Sekarang
                  </>
                )}
              </button>
            </div>
          </form>

          <div className="text-center text-sm text-gray-500">
            <p>✓ 100% Gratis • ✓ Tanpa Registrasi • ✓ Data Anda Aman</p>
          </div>
        </div>
      </section>

      <div id="results-section" className="scroll-mt-20">
        {mutation.isPending && (
          <section className="w-full py-16 bg-gradient-to-b from-gray-50 to-white">
            <div className="container mx-auto px-4">
              <div className="flex flex-col items-center justify-center text-gray-600 max-w-md mx-auto">
                <div className="relative mb-6">
                  <div className="absolute inset-0 bg-primary-400 rounded-full blur-xl opacity-30 animate-pulse" />
                  <Loader2 className="relative h-16 w-16 animate-spin text-primary-600" />
                </div>
                <h3 className="text-2xl font-bold text-gray-900 mb-2">
                  Sedang Menganalisa Link...
                </h3>
                <p className="text-base text-center text-gray-600">
                  Mohon tunggu sebentar. Kami sedang memeriksa keamanan link
                  Anda menggunakan database keamanan terpercaya.
                </p>
                <div className="mt-6 flex items-center gap-2 text-sm text-gray-500">
                  <div className="w-2 h-2 bg-primary-500 rounded-full animate-pulse" />
                  <span>Memeriksa database ancaman...</span>
                </div>
              </div>
            </div>
          </section>
        )}

        {mutation.isSuccess && (
          <section className="w-full py-16 bg-gradient-to-b from-gray-50 to-white">
            <div className="container mx-auto px-4 flex justify-center">
              <ResultCard data={mutation.data} />
            </div>
          </section>
        )}

        {mutation.isError && !error && (
          <section className="w-full py-16 bg-gradient-to-b from-gray-50 to-white">
            <div className="container mx-auto px-4 max-w-2xl">
              <div className="rounded-xl border-2 border-danger-500 bg-danger-50 p-8 text-center shadow-lg">
                <div className="flex justify-center mb-4">
                  <div className="flex items-center justify-center w-16 h-16 rounded-full bg-danger-100">
                    <Loader2 className="h-8 w-8 text-danger-600" />
                  </div>
                </div>
                <h2 className="text-2xl md:text-3xl font-bold text-danger-900 mb-3">
                  Terjadi Kesalahan
                </h2>
                <p className="text-base md:text-lg text-danger-700">
                  {mutation.error.message}
                </p>
                <button
                  onClick={() => mutation.reset()}
                  className="mt-6 px-6 py-3 bg-danger-600 text-white font-semibold rounded-lg hover:bg-danger-700 transition-colors"
                >
                  Coba Lagi
                </button>
              </div>
            </div>
          </section>
        )}
      </div>

      <HowItWorks />

      <FAQSection />

      <section className="w-full py-16 md:py-20 bg-gradient-to-br from-primary-600 via-primary-700 to-primary-800 text-white">
        <div className="container mx-auto px-4 text-center max-w-4xl">
          <h2 className="text-3xl md:text-4xl lg:text-5xl font-bold mb-6">
            Siap Melindungi Diri Anda?
          </h2>
          <p className="text-lg md:text-xl text-primary-100 mb-10 max-w-2xl mx-auto">
            Jangan tunggu sampai terlambat. Cek link mencurigakan sekarang dan
            hindari menjadi korban penipuan online.
          </p>
          <button
            onClick={scrollToScanner}
            className="inline-flex items-center gap-3 px-8 md:px-10 py-4 md:py-5 bg-white text-primary-700 font-bold text-lg md:text-xl rounded-xl shadow-2xl hover:shadow-3xl hover:bg-gray-50 transition-all transform hover:scale-105 active:scale-95"
          >
            <Scan className="h-6 w-6" />
            Cek Link Sekarang - Gratis!
          </button>
        </div>
      </section>

      <footer className="w-full py-10 md:py-12 bg-gray-900 text-gray-300 border-t border-gray-800">
        <div className="container mx-auto px-4">
          <div className="grid grid-cols-1 md:grid-cols-3 gap-8 md:gap-12 mb-8">
            <div>
              <div className="flex items-center gap-3 mb-4">
                <div className="flex items-center justify-center w-10 h-10 rounded-full bg-gradient-to-br from-primary-500 to-primary-700">
                  <ShieldCheck className="h-6 w-6 text-white" />
                </div>
                <h3 className="text-xl font-bold text-white">Scam Buster</h3>
              </div>
              <p className="text-sm leading-relaxed text-gray-400">
                Melindungi masyarakat Indonesia dari penipuan online sejak 2024.
                Proyek open-source yang dibuat dengan ❤️ untuk keamanan digital
                kita semua.
              </p>
            </div>

            <div>
              <h4 className="text-lg font-bold text-white mb-4">
                Tentang Kami
              </h4>
              <ul className="space-y-2 text-sm">
                <li>
                  <a
                    href="#"
                    className="hover:text-primary-400 transition-colors"
                  >
                    Cara Kerja
                  </a>
                </li>
                <li>
                  <a
                    href="#"
                    className="hover:text-primary-400 transition-colors"
                  >
                    FAQ
                  </a>
                </li>
                <li>
                  <a
                    href="#"
                    className="hover:text-primary-400 transition-colors"
                  >
                    Kebijakan Privasi
                  </a>
                </li>
                <li>
                  <a
                    href="#"
                    className="hover:text-primary-400 transition-colors"
                  >
                    Syarat & Ketentuan
                  </a>
                </li>
              </ul>
            </div>

            <div>
              <h4 className="text-lg font-bold text-white mb-4">Bantuan</h4>
              <ul className="space-y-2 text-sm">
                <li>
                  <a
                    href="#"
                    className="hover:text-primary-400 transition-colors"
                  >
                    Laporkan Bug
                  </a>
                </li>
                <li>
                  <a
                    href="#"
                    className="hover:text-primary-400 transition-colors"
                  >
                    Hubungi Kami
                  </a>
                </li>
                <li>
                  <a
                    href="#"
                    className="hover:text-primary-400 transition-colors"
                  >
                    Kontribusi
                  </a>
                </li>
                <li>
                  <a
                    href="https://github.com"
                    target="_blank"
                    rel="noopener noreferrer"
                    className="hover:text-primary-400 transition-colors"
                  >
                    GitHub Repository
                  </a>
                </li>
              </ul>
            </div>
          </div>

          <div className="border-t border-gray-800 pt-8 text-center">
            <p className="text-sm text-gray-500">
              &copy; {new Date().getFullYear()} Scam Buster. Seluruh hak cipta
              dilindungi.
            </p>
            <p className="text-xs text-gray-600 mt-2">
              Dibuat untuk membantu melindungi masyarakat Indonesia dari
              penipuan online yang semakin marak.
            </p>
          </div>
        </div>
      </footer>
    </div>
  );
}

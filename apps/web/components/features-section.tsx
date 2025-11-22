"use client";

import {
  Shield,
  Zap,
  Eye,
  Lock,
  Globe,
  TrendingUp,
} from "lucide-react";

interface Feature {
  icon: React.ReactNode;
  title: string;
  description: string;
}

const features: Feature[] = [
  {
    icon: <Shield className="h-8 w-8" />,
    title: "Perlindungan Multi-Layer",
    description:
      "Menggunakan Google Safe Browsing, VirusTotal, dan deteksi typosquatting untuk analisis menyeluruh.",
  },
  {
    icon: <Zap className="h-8 w-8" />,
    title: "Hasil Instan",
    description:
      "Dapatkan hasil analisis dalam hitungan detik. Cepat, akurat, dan mudah digunakan.",
  },
  {
    icon: <Eye className="h-8 w-8" />,
    title: "Deteksi Link Pendek",
    description:
      "Otomatis mengikuti dan mengecek tujuan akhir dari link pendek seperti bit.ly atau tinyurl.",
  },
  {
    icon: <Lock className="h-8 w-8" />,
    title: "100% Gratis & Aman",
    description:
      "Tidak ada biaya tersembunyi. Data Anda tidak disimpan atau dibagikan kepada pihak ketiga.",
  },
  {
    icon: <Globe className="h-8 w-8" />,
    title: "Database Terpercaya",
    description:
      "Terhubung dengan database keamanan global yang terus diperbarui setiap hari.",
  },
  {
    icon: <TrendingUp className="h-8 w-8" />,
    title: "Terus Berkembang",
    description:
      "Teknologi deteksi kami terus ditingkatkan untuk menghadapi ancaman terbaru.",
  },
];

export function FeaturesSection() {
  return (
    <section className="w-full py-16 md:py-24 bg-gradient-to-b from-gray-50 to-white">
      <div className="container mx-auto px-4 max-w-7xl">
        <div className="text-center mb-12 md:mb-16">
          <h2 className="text-3xl md:text-4xl font-bold text-gray-900 mb-4">
            Kenapa Pilih Scam Buster?
          </h2>
          <p className="text-lg md:text-xl text-gray-600 max-w-2xl mx-auto">
            Teknologi keamanan terdepan untuk melindungi Anda dari penipuan
            online
          </p>
        </div>

        <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-6 md:gap-8">
          {features.map((feature, index) => (
            <div
              key={index}
              className="group bg-white rounded-xl p-6 md:p-8 border-2 border-gray-200 hover:border-primary-400 hover:shadow-xl transition-all duration-300 hover:-translate-y-1"
            >
              <div className="flex items-center justify-center w-16 h-16 rounded-full bg-primary-100 text-primary-600 mb-5 group-hover:bg-primary-600 group-hover:text-white transition-colors">
                {feature.icon}
              </div>
              <h3 className="text-xl font-bold text-gray-900 mb-3">
                {feature.title}
              </h3>
              <p className="text-base text-gray-600 leading-relaxed">
                {feature.description}
              </p>
            </div>
          ))}
        </div>
      </div>
    </section>
  );
}

"use client";

import { Search, Shield, CheckCircle } from "lucide-react";

interface Step {
  number: string;
  icon: React.ReactNode;
  title: string;
  description: string;
}

const steps: Step[] = [
  {
    number: "01",
    icon: <Search className="h-10 w-10" />,
    title: "Masukkan Link",
    description:
      "Salin dan tempel link yang mencurigakan ke dalam kolom pencarian di atas. Bisa dari WhatsApp, SMS, email, atau media sosial.",
  },
  {
    number: "02",
    icon: <Shield className="h-10 w-10" />,
    title: "Analisis Otomatis",
    description:
      "Sistem kami akan menganalisis link menggunakan database keamanan global, deteksi typosquatting, dan pemeriksaan malware secara menyeluruh.",
  },
  {
    number: "03",
    icon: <CheckCircle className="h-10 w-10" />,
    title: "Lihat Hasil",
    description:
      "Dalam hitungan detik, Anda akan mendapat laporan lengkap apakah link tersebut aman, mencurigakan, atau berbahaya untuk dikunjungi.",
  },
];

export function HowItWorks() {
  return (
    <section className="w-full py-16 md:py-24 bg-white">
      <div className="container mx-auto px-4 max-w-6xl">
        <div className="text-center mb-12 md:mb-16">
          <h2 className="text-3xl md:text-4xl font-bold text-gray-900 mb-4">
            Cara Kerja Scam Buster
          </h2>
          <p className="text-lg md:text-xl text-gray-600 max-w-2xl mx-auto">
            Mudah digunakan, hanya dalam 3 langkah sederhana
          </p>
        </div>

        <div className="grid grid-cols-1 md:grid-cols-3 gap-8 md:gap-12 relative">
          {steps.map((step, index) => (
            <div key={index} className="relative">
              <div className="flex flex-col items-center text-center">
                <div className="mb-6 flex flex-col items-center">
                  <div className="text-5xl font-bold text-primary-200 mb-4 select-none">
                    {step.number}
                  </div>
                  <div className="flex items-center justify-center w-20 h-20 rounded-full bg-gradient-to-br from-primary-500 to-primary-700 text-white shadow-lg">
                    {step.icon}
                  </div>
                </div>

                <h3 className="text-xl md:text-2xl font-bold text-gray-900 mb-3">
                  {step.title}
                </h3>
                <p className="text-base text-gray-600 leading-relaxed">
                  {step.description}
                </p>
              </div>

              {index < steps.length - 1 && (
                <div className="hidden md:block absolute top-20 left-[60%] w-[80%] h-0.5 bg-gradient-to-r from-primary-300 to-transparent">
                  <div className="absolute right-0 top-1/2 -translate-y-1/2 w-0 h-0 border-t-4 border-t-transparent border-b-4 border-b-transparent border-l-8 border-l-primary-300" />
                </div>
              )}
            </div>
          ))}
        </div>
      </div>
    </section>
  );
}

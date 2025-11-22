"use client";

import { useState } from "react";
import { ChevronDown } from "lucide-react";
import { cn } from "@/lib/utils";

interface FAQItem {
  question: string;
  answer: string;
}

const faqs: FAQItem[] = [
  {
    question: "Apa itu link berbahaya?",
    answer:
      "Link berbahaya adalah tautan yang mengarah ke website yang dirancang untuk mencuri informasi pribadi Anda, menginstal malware, atau melakukan penipuan. Link ini sering terlihat seperti website resmi, tetapi sebenarnya palsu.",
  },
  {
    question: "Bagaimana cara kerja Scam Buster?",
    answer:
      "Scam Buster menganalisis link menggunakan beberapa metode: (1) Memeriksa database ancaman Google Safe Browsing, (2) Mengecek reputasi link di VirusTotal, (3) Mendeteksi typosquatting (nama domain palsu yang mirip), dan (4) Menganalisis pola URL yang mencurigakan. Semua ini dilakukan dalam hitungan detik.",
  },
  {
    question: "Apakah aman memasukkan link di sini?",
    answer:
      "Ya, sangat aman. Kami hanya menganalisis link tanpa mengunjungi website tersebut secara langsung. Data Anda tidak disimpan secara permanen dan kami tidak membagikan informasi Anda kepada pihak ketiga.",
  },
  {
    question: "Apa yang harus saya lakukan jika link terdeteksi berbahaya?",
    answer:
      "Jangan klik link tersebut! Jika Anda menerima link ini melalui pesan atau email, laporkan sebagai spam dan blokir pengirimnya. Jika link tersebut mengaku dari bank atau institusi resmi, hubungi mereka langsung melalui nomor telepon atau website resmi mereka (bukan dari link tersebut).",
  },
  {
    question: "Apakah link pendek (bit.ly, tinyurl, dll) bisa dicek?",
    answer:
      "Ya! Scam Buster secara otomatis mengikuti link pendek dan mengecek tujuan akhirnya. Kami akan memberitahu Anda jika link pendek mengarah ke website yang mencurigakan atau berbahaya.",
  },
  {
    question: "Berapa lama waktu yang dibutuhkan untuk mengecek link?",
    answer:
      "Biasanya hanya membutuhkan 2-5 detik untuk menganalisis sebuah link. Waktu dapat bervariasi tergantung pada jumlah redirect dan kompleksitas URL yang diperiksa.",
  },
  {
    question: "Apakah hasil pengecekan 100% akurat?",
    answer:
      "Kami menggunakan database keamanan terpercaya dan teknologi deteksi terkini untuk memberikan hasil seakurat mungkin. Namun, ancaman baru muncul setiap hari. Jika Anda ragu, selalu lebih baik untuk tidak mengklik link tersebut dan verifikasi langsung dengan sumber resmi.",
  },
  {
    question: "Apakah layanan ini gratis?",
    answer:
      "Ya, Scam Buster adalah layanan gratis dan open-source. Kami membuat tools ini untuk membantu melindungi masyarakat Indonesia dari penipuan online yang semakin marak.",
  },
];

export function FAQSection() {
  const [openIndex, setOpenIndex] = useState<number | null>(null);

  const toggleFAQ = (index: number) => {
    setOpenIndex(openIndex === index ? null : index);
  };

  return (
    <section className="w-full py-16 md:py-24 bg-white">
      <div className="container mx-auto px-4 max-w-4xl">
        <div className="text-center mb-12">
          <h2 className="text-3xl md:text-4xl font-bold text-gray-900 mb-4">
            Pertanyaan yang Sering Diajukan
          </h2>
          <p className="text-lg text-gray-600">
            Jawaban untuk pertanyaan umum tentang Scam Buster
          </p>
        </div>

        <div className="space-y-4">
          {faqs.map((faq, index) => (
            <div
              key={index}
              className="border-2 border-gray-200 rounded-lg overflow-hidden hover:border-primary-300 transition-colors"
            >
              <button
                onClick={() => toggleFAQ(index)}
                className="w-full px-6 py-5 flex items-center justify-between text-left bg-white hover:bg-gray-50 transition-colors"
              >
                <span className="text-lg font-semibold text-gray-900 pr-4">
                  {faq.question}
                </span>
                <ChevronDown
                  className={cn(
                    "h-6 w-6 text-primary-600 flex-shrink-0 transition-transform duration-200",
                    openIndex === index && "rotate-180"
                  )}
                />
              </button>
              <div
                className={cn(
                  "overflow-hidden transition-all duration-300 ease-in-out",
                  openIndex === index
                    ? "max-h-96 opacity-100"
                    : "max-h-0 opacity-0"
                )}
              >
                <div className="px-6 py-5 bg-gray-50 border-t-2 border-gray-200">
                  <p className="text-base text-gray-700 leading-relaxed">
                    {faq.answer}
                  </p>
                </div>
              </div>
            </div>
          ))}
        </div>
      </div>
    </section>
  );
}

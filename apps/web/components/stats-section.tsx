"use client";

import { Shield, Users, Clock, TrendingUp } from "lucide-react";
import { useEffect, useState } from "react";

interface Stat {
  icon: React.ReactNode;
  value: string;
  label: string;
  suffix?: string;
}

export function StatsSection() {
  const [mounted, setMounted] = useState(false);

  useEffect(() => {
    setMounted(true);
  }, []);

  const stats: Stat[] = [
    {
      icon: <Shield className="h-8 w-8" />,
      value: "10,000",
      suffix: "+",
      label: "Link Telah Dicek",
    },
    {
      icon: <Users className="h-8 w-8" />,
      value: "5,000",
      suffix: "+",
      label: "Pengguna Terlindungi",
    },
    {
      icon: <Clock className="h-8 w-8" />,
      value: "2",
      suffix: " detik",
      label: "Waktu Rata-rata",
    },
    {
      icon: <TrendingUp className="h-8 w-8" />,
      value: "98",
      suffix: "%",
      label: "Tingkat Akurasi",
    },
  ];

  return (
    <section className="w-full py-12 md:py-16 bg-gradient-to-r from-primary-600 to-primary-800">
      <div className="container mx-auto px-4 max-w-6xl">
        <div className="grid grid-cols-2 md:grid-cols-4 gap-8">
          {stats.map((stat, index) => (
            <div
              key={index}
              className="flex flex-col items-center text-center text-white"
            >
              <div className="mb-3 opacity-80">{stat.icon}</div>
              <div className="text-3xl md:text-4xl font-bold mb-1">
                {mounted ? stat.value : "0"}
                {stat.suffix}
              </div>
              <div className="text-sm md:text-base text-primary-100 font-medium">
                {stat.label}
              </div>
            </div>
          ))}
        </div>
      </div>
    </section>
  );
}

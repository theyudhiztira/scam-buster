"use client";

import { ScanResult } from "@/types";
import {
  ShieldCheck,
  ShieldAlert,
  AlertTriangle,
  Skull,
  Copy,
  ExternalLink,
  Info,
  Link2,
  Bug,
  UserX,
  Fingerprint,
  CheckCircle,
  XCircle,
  Clock,
  TrendingUp,
} from "lucide-react";
import { cn } from "@/lib/utils";
import { useState } from "react";
import Image from "next/image";

interface ResultCardProps {
  data: ScanResult;
}

const VERDICT_CONFIG = {
  SAFE: {
    icon: <ShieldCheck className="h-20 w-20 text-success-600" />,
    title: "Link Aman ✓",
    subtitle: "Link ini aman untuk dikunjungi",
    bgGradient: "from-success-50 to-success-100",
    borderColor: "border-success-400",
    textColor: "text-success-900",
    badgeBg: "bg-success-600",
    iconBg: "bg-success-100",
  },
  MALICIOUS: {
    icon: <Skull className="h-20 w-20 text-danger-600" />,
    title: "BERBAHAYA!",
    subtitle: "Jangan kunjungi link ini - terdeteksi sebagai ancaman",
    bgGradient: "from-danger-50 to-danger-100",
    borderColor: "border-danger-500",
    textColor: "text-danger-900",
    badgeBg: "bg-danger-600",
    iconBg: "bg-danger-100",
  },
  SUSPICIOUS: {
    icon: <ShieldAlert className="h-20 w-20 text-warning-600" />,
    title: "Mencurigakan",
    subtitle: "Link ini memiliki indikator yang mencurigakan",
    bgGradient: "from-warning-50 to-warning-100",
    borderColor: "border-warning-500",
    textColor: "text-warning-900",
    badgeBg: "bg-warning-600",
    iconBg: "bg-warning-100",
  },
  UNKNOWN: {
    icon: <AlertTriangle className="h-20 w-20 text-gray-600" />,
    title: "Tidak Dikenali",
    subtitle: "Tidak dapat memverifikasi keamanan link ini",
    bgGradient: "from-gray-100 to-gray-200",
    borderColor: "border-gray-400",
    textColor: "text-gray-900",
    badgeBg: "bg-gray-600",
    iconBg: "bg-gray-200",
  },
};

const ThreatDetail = ({
  icon,
  title,
  children,
  severity = "high",
}: {
  icon: React.ReactNode;
  title: string;
  children: React.ReactNode;
  severity?: "high" | "medium" | "low";
}) => {
  const severityColors = {
    high: "bg-danger-50 border-danger-200",
    medium: "bg-warning-50 border-warning-200",
    low: "bg-gray-50 border-gray-200",
  };

  return (
    <div
      className={cn(
        "flex items-start gap-4 rounded-xl p-5 border-2 shadow-sm hover:shadow-md transition-shadow",
        severityColors[severity],
      )}
    >
      <div className="flex-shrink-0 w-10 h-10 flex items-center justify-center rounded-full bg-white shadow-sm">
        {icon}
      </div>
      <div className="flex-1">
        <p className="font-bold text-lg text-gray-900 mb-2">{title}</p>
        <div className="text-base text-gray-700 leading-relaxed">
          {children}
        </div>
      </div>
    </div>
  );
};

export function ResultCard({ data }: ResultCardProps) {
  const config = VERDICT_CONFIG[data.verdict] || VERDICT_CONFIG.UNKNOWN;
  const [copied, setCopied] = useState(false);
  const [showDetails, setShowDetails] = useState(false);

  const handleCopy = () => {
    navigator.clipboard.writeText(JSON.stringify(data, null, 2));
    setCopied(true);
    setTimeout(() => setCopied(false), 2000);
  };

  const riskLevel =
    data.risk_score >= 70
      ? "Sangat Tinggi"
      : data.risk_score >= 50
        ? "Tinggi"
        : data.risk_score >= 30
          ? "Sedang"
          : "Rendah";

  const riskColor =
    data.risk_score >= 70
      ? "text-danger-600"
      : data.risk_score >= 50
        ? "text-warning-600"
        : data.risk_score >= 30
          ? "text-warning-500"
          : "text-success-600";

  return (
    <div className="w-full max-w-4xl animate-slide-up">
      <div
        className={cn(
          "rounded-2xl border-3 shadow-2xl overflow-hidden",
          config.borderColor,
        )}
      >
        <div
          className={cn(
            "bg-gradient-to-br p-8 md:p-12 text-center",
            config.bgGradient,
          )}
        >
          <div className="flex justify-center mb-6">
            <div className={cn("p-6 rounded-full shadow-lg", config.iconBg)}>
              {config.icon}
            </div>
          </div>

          <h2
            className={cn(
              "text-4xl md:text-5xl font-bold tracking-tight mb-3",
              config.textColor,
            )}
          >
            {config.title}
          </h2>
          <p className="text-lg md:text-xl text-gray-700 max-w-2xl mx-auto">
            {config.subtitle}
          </p>

          <div className="flex flex-wrap items-center justify-center gap-4 mt-8">
            <div className="flex items-center gap-2 px-5 py-2.5 bg-white rounded-full shadow-md text-sm font-semibold">
              <TrendingUp className={cn("h-5 w-5", riskColor)} />
              <span className="text-gray-700">Risk Score:</span>
              <span className={cn("font-bold", riskColor)}>
                {data.risk_score}/100
              </span>
              <span
                className={cn(
                  "text-xs px-2 py-1 rounded-full bg-gray-100",
                  riskColor,
                )}
              >
                {riskLevel}
              </span>
            </div>
            <div className="flex items-center gap-2 px-5 py-2.5 bg-white rounded-full shadow-md text-sm font-semibold">
              <Clock className="h-5 w-5 text-gray-600" />
              <span className="text-gray-700">Telah dicek:</span>
              <span className="font-bold text-gray-900">
                {data.scan_count}x
              </span>
            </div>
          </div>
        </div>

        <div className="bg-white p-6 md:p-10">
          {data.verdict === "SAFE" &&
            data.typosquatting_check.matched_institution && (
              <div className="mb-8">
                <div className="flex flex-col items-center gap-6 rounded-2xl bg-gradient-to-br from-success-50 to-white p-8 border-2 border-success-200 shadow-lg">
                  <div className="relative flex items-center justify-center w-24 h-24 bg-white rounded-2xl shadow-md p-4">
                    <Image
                      src={
                        data.typosquatting_check.matched_institution.logo_url
                      }
                      alt={data.typosquatting_check.matched_institution.name}
                      fill
                      className="object-contain p-2"
                      unoptimized
                    />
                  </div>
                  <div className="text-center">
                    <p className="text-xl md:text-2xl text-gray-800 mb-2">
                      Website Resmi dari
                    </p>
                    <p className="text-2xl md:text-3xl font-bold text-gray-900">
                      {data.typosquatting_check.matched_institution.name}
                    </p>
                  </div>
                  <a
                    href={data.final_url}
                    target="_blank"
                    rel="noopener noreferrer"
                    className="inline-flex items-center gap-3 rounded-xl bg-gradient-to-r from-success-600 to-success-700 px-8 py-4 text-lg font-bold text-white shadow-lg hover:shadow-xl hover:from-success-700 hover:to-success-800 transition-all transform hover:scale-105 active:scale-95"
                  >
                    <ExternalLink className="h-6 w-6" />
                    Kunjungi Website Aman
                  </a>
                </div>
              </div>
            )}

          {(data.verdict === "MALICIOUS" || data.verdict === "SUSPICIOUS") && (
            <div className="mb-8">
              <div className="flex items-center gap-3 mb-6">
                <div className="flex items-center justify-center w-10 h-10 rounded-full bg-danger-100">
                  <XCircle className="h-6 w-6 text-danger-600" />
                </div>
                <h3 className="text-2xl md:text-3xl font-bold text-gray-900">
                  Ancaman Terdeteksi
                </h3>
              </div>

              <div className="space-y-4">
                {data.original_url !== data.final_url && (
                  <ThreatDetail
                    icon={<Link2 className="h-6 w-6 text-danger-600" />}
                    title="Link Redirect Terdeteksi"
                    severity="high"
                  >
                    <p className="mb-2">
                      Link ini mengalihkan Anda ke website lain:
                    </p>
                    <div className="bg-white p-3 rounded-lg border border-gray-200 space-y-2 text-sm">
                      <p className="break-all">
                        <span className="font-semibold text-gray-600">
                          Link awal:
                        </span>{" "}
                        <span className="text-gray-900">
                          {data.original_url}
                        </span>
                      </p>
                      <div className="flex items-center justify-center text-danger-500">
                        <ArrowDown className="h-4 w-4" />
                      </div>
                      <p className="break-all">
                        <span className="font-semibold text-gray-600">
                          Tujuan akhir:
                        </span>{" "}
                        <span className="text-danger-700 font-medium">
                          {data.final_url}
                        </span>
                      </p>
                    </div>
                  </ThreatDetail>
                )}

                {data.vt_data.positives > 0 && (
                  <ThreatDetail
                    icon={<Bug className="h-6 w-6 text-danger-600" />}
                    title="Terdeteksi oleh Antivirus"
                    severity="high"
                  >
                    <div className="flex items-center gap-3 mb-2">
                      <div className="flex-1">
                        <div className="w-full bg-gray-200 rounded-full h-3 overflow-hidden">
                          <div
                            className="bg-gradient-to-r from-danger-500 to-danger-600 h-3 rounded-full transition-all"
                            style={{
                              width: `${(data.vt_data.positives / data.vt_data.total) * 100}%`,
                            }}
                          />
                        </div>
                      </div>
                      <span className="font-bold text-danger-700 text-lg">
                        {data.vt_data.positives}/{data.vt_data.total}
                      </span>
                    </div>
                    <p>
                      <span className="font-bold text-danger-700">
                        {data.vt_data.positives}
                      </span>{" "}
                      dari{" "}
                      <span className="font-bold">{data.vt_data.total}</span>{" "}
                      mesin antivirus menandai link ini sebagai ancaman.
                    </p>
                  </ThreatDetail>
                )}

                {data.gsb_data?.threats?.includes("SOCIAL_ENGINEERING") && (
                  <ThreatDetail
                    icon={<UserX className="h-6 w-6 text-danger-600" />}
                    title="Upaya Penipuan (Social Engineering)"
                    severity="high"
                  >
                    <p className="mb-2">
                      Google Safe Browsing mendeteksi upaya rekayasa sosial pada
                      link ini. Website ini mungkin mencoba:
                    </p>
                    <ul className="list-disc list-inside space-y-1 text-sm bg-white p-3 rounded-lg border border-gray-200">
                      <li>Mencuri informasi login (username & password)</li>
                      <li>Meminta data kartu kredit atau rekening bank</li>
                      <li>Menipu Anda untuk mengunduh malware</li>
                      <li>Berpura-pura sebagai website resmi</li>
                    </ul>
                  </ThreatDetail>
                )}

                {data.typosquatting_check.is_typosquatting && (
                  <ThreatDetail
                    icon={<Fingerprint className="h-6 w-6 text-warning-600" />}
                    title="Typosquatting Terdeteksi"
                    severity="medium"
                  >
                    <p className="mb-2">
                      Nama domain ini sengaja dibuat mirip dengan website
                      terkenal untuk menipu pengguna:
                    </p>
                    <div className="bg-white p-3 rounded-lg border border-gray-200">
                      <p className="text-sm">
                        <span className="font-semibold text-gray-600">
                          Menyerupai:
                        </span>{" "}
                        <span className="font-bold text-warning-700">
                          {data.typosquatting_check.matched_institution?.name}
                        </span>
                      </p>
                    </div>
                    <p className="mt-2 text-sm text-gray-600">
                      💡 Selalu periksa ejaan domain dengan teliti sebelum
                      memasukkan informasi pribadi.
                    </p>
                  </ThreatDetail>
                )}
              </div>

              <div className="mt-8 p-6 bg-gradient-to-br from-danger-50 to-white rounded-xl border-2 border-danger-200">
                <h4 className="font-bold text-xl text-danger-900 mb-3 flex items-center gap-2">
                  <AlertTriangle className="h-6 w-6" />
                  Apa yang harus dilakukan?
                </h4>
                <ul className="space-y-2 text-base text-gray-700">
                  <li className="flex items-start gap-2">
                    <CheckCircle className="h-5 w-5 text-success-600 flex-shrink-0 mt-0.5" />
                    <span>
                      <strong>Jangan klik</strong> link tersebut
                    </span>
                  </li>
                  <li className="flex items-start gap-2">
                    <CheckCircle className="h-5 w-5 text-success-600 flex-shrink-0 mt-0.5" />
                    <span>Laporkan pesan sebagai spam dan blokir pengirim</span>
                  </li>
                  <li className="flex items-start gap-2">
                    <CheckCircle className="h-5 w-5 text-success-600 flex-shrink-0 mt-0.5" />
                    <span>
                      Jika mengaku dari bank/institusi, hubungi mereka langsung
                      via nomor resmi
                    </span>
                  </li>
                  <li className="flex items-start gap-2">
                    <CheckCircle className="h-5 w-5 text-success-600 flex-shrink-0 mt-0.5" />
                    <span>
                      Bagikan hasil pengecekan ini kepada orang lain agar tidak
                      tertipu
                    </span>
                  </li>
                </ul>
              </div>
            </div>
          )}

          <div className="mt-8">
            <button
              onClick={() => setShowDetails(!showDetails)}
              className="w-full flex items-center justify-between px-6 py-4 bg-gray-100 hover:bg-gray-200 rounded-xl transition-colors group"
            >
              <div className="flex items-center gap-3">
                <Info className="h-5 w-5 text-gray-600" />
                <span className="font-semibold text-gray-800">
                  Detail Teknis
                </span>
              </div>
              <ChevronDown
                className={cn(
                  "h-5 w-5 text-gray-600 transition-transform",
                  showDetails && "rotate-180",
                )}
              />
            </button>

            <div
              className={cn(
                "overflow-hidden transition-all duration-300",
                showDetails ? "max-h-96 opacity-100 mt-4" : "max-h-0 opacity-0",
              )}
            >
              <div className="rounded-xl bg-gray-900 p-6 text-gray-100 space-y-3 text-sm font-mono border border-gray-700 shadow-inner">
                <div>
                  <span className="text-gray-400">Risk Score:</span>{" "}
                  <span className={cn("font-bold", riskColor)}>
                    {data.risk_score}/100
                  </span>{" "}
                  <span className="text-gray-500">({riskLevel})</span>
                </div>
                <div>
                  <span className="text-gray-400">Verdict:</span>{" "}
                  <span className="font-bold text-white">{data.verdict}</span>
                </div>
                <div className="border-t border-gray-700 pt-3">
                  <p className="text-gray-400 mb-1">URL Asli:</p>
                  <p className="break-all text-primary-400">
                    {data.original_url}
                  </p>
                </div>
                <div className="border-t border-gray-700 pt-3">
                  <p className="text-gray-400 mb-1">URL Tujuan Akhir:</p>
                  <p className="break-all text-primary-400">{data.final_url}</p>
                </div>
                <div className="border-t border-gray-700 pt-3">
                  <span className="text-gray-400">VirusTotal:</span>{" "}
                  <span className="text-white">
                    {data.vt_data.positives}/{data.vt_data.total} detections
                  </span>
                </div>
                <div>
                  <span className="text-gray-400">Scan Count:</span>{" "}
                  <span className="text-white">{data.scan_count}</span>
                </div>
              </div>
            </div>
          </div>

          <div className="mt-8 flex flex-col sm:flex-row gap-4 justify-center">
            <button
              onClick={handleCopy}
              className="inline-flex items-center justify-center gap-3 px-6 py-3.5 bg-gray-800 text-white font-semibold rounded-xl hover:bg-gray-900 transition-all shadow-lg hover:shadow-xl transform hover:scale-105 active:scale-95"
            >
              {copied ? (
                <>
                  <CheckCircle className="h-5 w-5" />
                  Tersalin!
                </>
              ) : (
                <>
                  <Copy className="h-5 w-5" />
                  Salin Laporan
                </>
              )}
            </button>
          </div>
        </div>
      </div>
    </div>
  );
}

function ChevronDown({ className }: { className?: string }) {
  return (
    <svg
      xmlns="http://www.w3.org/2000/svg"
      width="24"
      height="24"
      viewBox="0 0 24 24"
      fill="none"
      stroke="currentColor"
      strokeWidth="2"
      strokeLinecap="round"
      strokeLinejoin="round"
      className={className}
    >
      <path d="m6 9 6 6 6-6" />
    </svg>
  );
}

function ArrowDown({ className }: { className?: string }) {
  return (
    <svg
      xmlns="http://www.w3.org/2000/svg"
      width="24"
      height="24"
      viewBox="0 0 24 24"
      fill="none"
      stroke="currentColor"
      strokeWidth="2"
      strokeLinecap="round"
      strokeLinejoin="round"
      className={className}
    >
      <path d="M12 5v14" />
      <path d="m19 12-7 7-7-7" />
    </svg>
  );
}

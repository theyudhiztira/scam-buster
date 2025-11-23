-- Comprehensive Indonesian Banks Seed Data
-- Based on: https://id.wikipedia.org/wiki/Daftar_bank_di_Indonesia
-- Updated: 2025-11-22

-- Clear existing data
TRUNCATE TABLE valid_institutions;

-- HIMBARA (State-Owned Banks)
INSERT INTO valid_institutions (id, name, official_domains, logo_url) VALUES
(uuid_generate_v4()::text, 'Bank Mandiri', ARRAY['bankmandiri.co.id', 'livin.id', 'ibank.bankmandiri.co.id'], 'https://www.bankmandiri.co.id/'),
(uuid_generate_v4()::text, 'Bank Rakyat Indonesia', ARRAY['bri.co.id', 'ib.bri.co.id', 'bri.id'], 'https://www.bri.co.id/'),
(uuid_generate_v4()::text, 'Bank Negara Indonesia', ARRAY['bni.co.id', 'bni46.co.id', 'ibank.bni.co.id'], 'https://www.bni.co.id/'),
(uuid_generate_v4()::text, 'Bank Tabungan Negara', ARRAY['btn.co.id', 'ibtn.co.id', 'banktabungannegara.co.id'], 'https://www.btn.co.id/'),

-- Major Private Banks
(uuid_generate_v4()::text, 'Bank Central Asia', ARRAY['klikbca.com', 'bca.co.id', 'm-bca.com', 'ibank.klikbca.com'], 'https://www.bca.co.id/'),
(uuid_generate_v4()::text, 'Bank CIMB Niaga', ARRAY['cimb.co.id', 'cimbniaga.co.id', 'cimbniaga.com', 'octoclicks.co.id'], 'https://www.cimb.co.id/'),
(uuid_generate_v4()::text, 'Bank Danamon', ARRAY['danamon.co.id', 'd-bank.id'], 'https://www.danamon.co.id/'),
(uuid_generate_v4()::text, 'Bank Permata', ARRAY['permatabank.com', 'permatanet.com', 'permatabank.co.id'], 'https://www.permatabank.com/'),
(uuid_generate_v4()::text, 'Bank OCBC NISP', ARRAY['ocbc.id', 'ocbcnisp.com'], 'https://www.ocbc.id/'),
(uuid_generate_v4()::text, 'Bank Maybank Indonesia', ARRAY['maybank.co.id', 'm2u.com.my'], 'https://www.maybank.co.id/'),
(uuid_generate_v4()::text, 'Bank Panin', ARRAY['panin.co.id', 'paninbank.co.id'], 'https://www.panin.co.id/'),
(uuid_generate_v4()::text, 'Bank UOB Indonesia', ARRAY['uob.co.id', 'uobgroup.com'], 'https://www.uob.co.id/'),
(uuid_generate_v4()::text, 'Bank HSBC Indonesia', ARRAY['hsbc.co.id'], 'https://www.hsbc.co.id/'),
(uuid_generate_v4()::text, 'Bank DBS Indonesia', ARRAY['dbs.id'], 'https://www.dbs.id/'),

-- Sharia Banks
(uuid_generate_v4()::text, 'Bank Syariah Indonesia', ARRAY['bankbsi.co.id', 'bsinet.bankbsi.co.id', 'ibsi.co.id'], 'https://www.bankbsi.co.id/'),
(uuid_generate_v4()::text, 'Bank Muamalat Indonesia', ARRAY['muamalatbank.com', 'bankmuamalat.co.id'], 'https://www.bankmuamalat.co.id/'),
(uuid_generate_v4()::text, 'Bank Mega Syariah', ARRAY['megasyariah.co.id', 'bankmegasyariah.co.id'], 'https://www.megasyariah.co.id/'),
(uuid_generate_v4()::text, 'Bank BCA Syariah', ARRAY['bcasyariah.co.id'], 'https://www.bcasyariah.co.id/'),
(uuid_generate_v4()::text, 'Bank BTPN Syariah', ARRAY['btpnsyariah.com'], 'https://www.btpnsyariah.com/'),
(uuid_generate_v4()::text, 'Bank Panin Dubai Syariah', ARRAY['paninbanksyariah.co.id'], 'https://www.paninbanksyariah.co.id/'),
(uuid_generate_v4()::text, 'Bank Aladin Syariah', ARRAY['aladin.co.id'], 'https://www.aladin.co.id/'),
(uuid_generate_v4()::text, 'Bank KB Syariah', ARRAY['kbsyariah.co.id'], 'https://www.kbsyariah.co.id/'),

-- Digital Banks
(uuid_generate_v4()::text, 'Bank Jago', ARRAY['jago.com', 'bank-jago.com'], 'https://www.jago.com/'),
(uuid_generate_v4()::text, 'Bank Neo Commerce', ARRAY['neobank.co.id', 'bankneocommerce.co.id'], 'https://www.neobank.co.id/'),
(uuid_generate_v4()::text, 'Bank Seabank', ARRAY['seabank.co.id'], 'https://www.seabank.co.id/'),
(uuid_generate_v4()::text, 'Bank Digital BCA', ARRAY['blu.id'], 'https://www.blu.id/'),

-- Regional Banks (BPD)
(uuid_generate_v4()::text, 'Bank DKI', ARRAY['bankdki.co.id', 'dki.co.id'], 'https://www.bankdki.co.id/'),
(uuid_generate_v4()::text, 'Bank BJB', ARRAY['bankbjb.co.id', 'bjb.co.id'], 'https://www.bankbjb.co.id/'),
(uuid_generate_v4()::text, 'Bank Jatim', ARRAY['bankjatim.co.id'], 'https://www.bankjatim.co.id/'),
(uuid_generate_v4()::text, 'Bank Jateng', ARRAY['bankjateng.co.id'], 'https://www.bankjateng.co.id/'),
(uuid_generate_v4()::text, 'Bank BPD DIY', ARRAY['bpddiy.co.id'], 'https://www.bpddiy.co.id/'),
(uuid_generate_v4()::text, 'Bank BPD Bali', ARRAY['bpdbali.co.id'], 'https://www.bpdbali.co.id/'),
(uuid_generate_v4()::text, 'Bank Sumut', ARRAY['banksumut.com', 'sumut.co.id'], 'https://www.banksumut.com/'),
(uuid_generate_v4()::text, 'Bank Nagari', ARRAY['banknagari.co.id'], 'https://www.banknagari.co.id/'),
(uuid_generate_v4()::text, 'Bank Jambi', ARRAY['bankjambi.co.id'], 'https://www.bankjambi.co.id/'),
(uuid_generate_v4()::text, 'Bank Bengkulu', ARRAY['bankbengkulu.co.id'], 'https://www.bankbengkulu.co.id/'),
(uuid_generate_v4()::text, 'Bank Lampung', ARRAY['banklampung.co.id'], 'https://www.banklampung.co.id/'),
(uuid_generate_v4()::text, 'Bank Sumsel Babel', ARRAY['banksumselbabel.com'], 'https://www.banksumselbabel.com/'),
(uuid_generate_v4()::text, 'Bank Kalbar', ARRAY['bankkalbar.co.id'], 'https://www.bankkalbar.co.id/'),
(uuid_generate_v4()::text, 'Bank Kalteng', ARRAY['bankkalteng.co.id'], 'https://www.bankkalteng.co.id/'),
(uuid_generate_v4()::text, 'Bank Kalsel', ARRAY['bankkalsel.co.id'], 'https://www.bankkalsel.co.id/'),
(uuid_generate_v4()::text, 'Bank Kaltimtara', ARRAY['bankkaltimtara.co.id'], 'https://www.bankkaltimtara.co.id/'),
(uuid_generate_v4()::text, 'Bank Sulselbar', ARRAY['banksulselbar.co.id'], 'https://www.banksulselbar.co.id/'),
(uuid_generate_v4()::text, 'Bank Sulteng', ARRAY['banksulteng.co.id'], 'https://www.banksulteng.co.id/'),
(uuid_generate_v4()::text, 'Bank Sultra', ARRAY['banksultra.co.id'], 'https://www.banksultra.co.id/'),
(uuid_generate_v4()::text, 'Bank BSG', ARRAY['bankbsg.co.id'], 'https://www.bankbsg.co.id/'),
(uuid_generate_v4()::text, 'Bank Maluku Malut', ARRAY['bankmalukumalut.co.id'], 'https://www.bankmalukumalut.co.id/'),
(uuid_generate_v4()::text, 'Bank Papua', ARRAY['bankpapua.co.id'], 'https://www.bankpapua.co.id/'),
(uuid_generate_v4()::text, 'Bank Aceh Syariah', ARRAY['bankaceh.co.id'], 'https://www.bankaceh.co.id/'),
(uuid_generate_v4()::text, 'Bank NTB Syariah', ARRAY['bankntbsyariah.co.id'], 'https://www.bankntbsyariah.co.id/'),
(uuid_generate_v4()::text, 'Bank NTT', ARRAY['bankntt.co.id'], 'https://www.bankntt.co.id/'),
(uuid_generate_v4()::text, 'Bank BRK Syariah', ARRAY['bankrk.co.id'], 'https://www.bankrk.co.id/'),
(uuid_generate_v4()::text, 'Bank Banten', ARRAY['bankbanten.co.id'], 'https://www.bankbanten.co.id/'),

-- Other Private Banks
(uuid_generate_v4()::text, 'Bank Mega', ARRAY['bankmega.com', 'megabank.co.id'], 'https://www.bankmega.com/'),
(uuid_generate_v4()::text, 'Bank Bukopin', ARRAY['bukopin.co.id', 'bankbukopin.co.id'], 'https://www.bukopin.co.id/'),
(uuid_generate_v4()::text, 'Bank Sinarmas', ARRAY['banksinarmas.com', 'sinarmas.co.id'], 'https://www.banksinarmas.com/'),
(uuid_generate_v4()::text, 'Bank Commonwealth', ARRAY['commbank.co.id'], 'https://www.commbank.co.id/'),
(uuid_generate_v4()::text, 'Bank BTPN', ARRAY['btpn.com', 'bankbtpn.com'], 'https://www.btpn.com/'),
(uuid_generate_v4()::text, 'Bank Artha Graha Internasional', ARRAY['arthagraha.com'], 'https://www.arthagraha.com/'),
(uuid_generate_v4()::text, 'Bank Bumi Arta', ARRAY['bankbumiarta.co.id'], 'https://www.bankbumiarta.co.id/'),
(uuid_generate_v4()::text, 'Bank Capital Indonesia', ARRAY['bankcapital.co.id'], 'https://www.bankcapital.co.id/'),
(uuid_generate_v4()::text, 'Bank Ganesha', ARRAY['bankganesha.co.id'], 'https://www.bankganesha.co.id/'),
(uuid_generate_v4()::text, 'Bank Mayapada Internasional', ARRAY['bankmayapada.com'], 'https://www.bankmayapada.com/'),
(uuid_generate_v4()::text, 'Bank Mestika Dharma', ARRAY['bankmestika.co.id'], 'https://www.bankmestika.co.id/'),
(uuid_generate_v4()::text, 'Bank MNC Internasional', ARRAY['mncbank.co.id'], 'https://www.mncbank.co.id/'),
(uuid_generate_v4()::text, 'Bank Nationalnobu', ARRAY['nobubank.com'], 'https://www.nobubank.com/'),
(uuid_generate_v4()::text, 'Bank Oke Indonesia', ARRAY['bankoke.co.id'], 'https://www.bankoke.co.id/'),
(uuid_generate_v4()::text, 'Bank Sahabat Sampoerna', ARRAY['sahabatsampoerna.com'], 'https://www.sahabatsampoerna.com/'),
(uuid_generate_v4()::text, 'Bank Victoria Internasional', ARRAY['bankvictoria.co.id'], 'https://www.bankvictoria.co.id/'),
(uuid_generate_v4()::text, 'Bank Woori Saudara', ARRAY['bankwoorisaudara.com'], 'https://www.bankwoorisaudara.com/'),
(uuid_generate_v4()::text, 'Bank Multiarta Sentosa', ARRAY['multimas.co.id'], 'https://www.multimas.co.id/'),
(uuid_generate_v4()::text, 'Bank Index Selindo', ARRAY['bankindex.co.id'], 'https://www.bankindex.co.id/'),
(uuid_generate_v4()::text, 'Bank Ina Perdana', ARRAY['inaperdana.co.id'], 'https://www.inaperdana.co.id/'),
(uuid_generate_v4()::text, 'Bank QNB Indonesia', ARRAY['qnb.co.id'], 'https://www.qnb.co.id/'),
(uuid_generate_v4()::text, 'Bank China Construction Bank Indonesia', ARRAY['id.ccb.com'], 'https://www.id.ccb.com/'),

-- E-wallets and Payment Platforms
(uuid_generate_v4()::text, 'GoPay', ARRAY['gopay.co.id', 'gojek.com'], 'https://www.gojek.com/gopay/'),
(uuid_generate_v4()::text, 'OVO', ARRAY['ovo.id'], 'https://www.ovo.id/'),
(uuid_generate_v4()::text, 'DANA', ARRAY['dana.id'], 'https://www.dana.id/'),
(uuid_generate_v4()::text, 'ShopeePay', ARRAY['shopeepay.co.id', 'shopee.co.id'], 'https://shopee.co.id/'),
(uuid_generate_v4()::text, 'LinkAja', ARRAY['linkaja.id'], 'https://www.linkaja.id/'),
(uuid_generate_v4()::text, 'Doku', ARRAY['doku.com'], 'https://www.doku.com/'),
(uuid_generate_v4()::text, 'Tokopedia', ARRAY['tokopedia.com'], 'https://www.tokopedia.com/'),
(uuid_generate_v4()::text, 'Bukalapak', ARRAY['bukalapak.com'], 'https://www.bukalapak.com/'),
(uuid_generate_v4()::text, 'Blibli', ARRAY['blibli.com'], 'https://www.blibli.com/'),
(uuid_generate_v4()::text, 'Lazada', ARRAY['lazada.co.id'], 'https://www.lazada.co.id/'),
(uuid_generate_v4()::text, 'JD.ID', ARRAY['jd.id'], 'https://www.jd.id/'),
(uuid_generate_v4()::text, 'Grab', ARRAY['grab.com'], 'https://www.grab.com/')
ON CONFLICT DO NOTHING;

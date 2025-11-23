-- Add basic seed data for essential Indonesian banks
-- This migration adds the most commonly targeted financial institutions

INSERT INTO valid_institutions (id, name, official_domains, logo_url) VALUES
-- Major State-Owned Banks (HIMBARA)
(uuid_generate_v4()::text, 'Bank Central Asia', ARRAY['klikbca.com', 'bca.co.id', 'm-bca.com', 'ibank.klikbca.com'], 'https://www.bca.co.id/'),
(uuid_generate_v4()::text, 'Bank Mandiri', ARRAY['bankmandiri.co.id', 'livin.id', 'ibank.bankmandiri.co.id'], 'https://www.bankmandiri.co.id/'),
(uuid_generate_v4()::text, 'Bank Rakyat Indonesia', ARRAY['bri.co.id', 'ib.bri.co.id', 'bri.id'], 'https://www.bri.co.id/'),
(uuid_generate_v4()::text, 'Bank Negara Indonesia', ARRAY['bni.co.id', 'bni46.co.id', 'ibank.bni.co.id'], 'https://www.bni.co.id/'),
(uuid_generate_v4()::text, 'Bank Tabungan Negara', ARRAY['btn.co.id', 'ibtn.co.id', 'banktabungannegara.co.id'], 'https://www.btn.co.id/'),

-- Major Private Banks
(uuid_generate_v4()::text, 'Bank CIMB Niaga', ARRAY['cimb.co.id', 'cimbniaga.co.id', 'cimbniaga.com', 'octoclicks.co.id'], 'https://www.cimb.co.id/'),
(uuid_generate_v4()::text, 'Bank Danamon', ARRAY['danamon.co.id', 'd-bank.id'], 'https://www.danamon.co.id/'),
(uuid_generate_v4()::text, 'Bank Permata', ARRAY['permatabank.com', 'permatanet.com', 'permatabank.co.id'], 'https://www.permatabank.com/'),
(uuid_generate_v4()::text, 'Bank OCBC NISP', ARRAY['ocbc.id', 'ocbcnisp.com'], 'https://www.ocbc.id/'),
(uuid_generate_v4()::text, 'Bank Maybank Indonesia', ARRAY['maybank.co.id', 'm2u.com.my'], 'https://www.maybank.co.id/'),

-- Major Sharia Banks
(uuid_generate_v4()::text, 'Bank Syariah Indonesia', ARRAY['bankbsi.co.id', 'bsinet.bankbsi.co.id', 'ibsi.co.id'], 'https://www.bankbsi.co.id/'),
(uuid_generate_v4()::text, 'Bank Muamalat Indonesia', ARRAY['muamalatbank.com', 'bankmuamalat.co.id'], 'https://www.bankmuamalat.co.id/'),

-- Digital Banks
(uuid_generate_v4()::text, 'Bank Jago', ARRAY['jago.com', 'bank-jago.com'], 'https://www.jago.com/'),
(uuid_generate_v4()::text, 'Bank Digital BCA', ARRAY['blu.id'], 'https://www.blu.id/'),

-- Major E-wallets
(uuid_generate_v4()::text, 'GoPay', ARRAY['gopay.co.id', 'gojek.com'], 'https://www.gojek.com/gopay/'),
(uuid_generate_v4()::text, 'OVO', ARRAY['ovo.id'], 'https://www.ovo.id/'),
(uuid_generate_v4()::text, 'DANA', ARRAY['dana.id'], 'https://www.dana.id/'),
(uuid_generate_v4()::text, 'ShopeePay', ARRAY['shopeepay.co.id', 'shopee.co.id'], 'https://shopee.co.id/'),
(uuid_generate_v4()::text, 'LinkAja', ARRAY['linkaja.id'], 'https://www.linkaja.id/')

ON CONFLICT DO NOTHING;

-- Rollback comprehensive Indonesian banks seed data
-- This will remove all institutions and restore to the basic seed data

TRUNCATE TABLE valid_institutions;

-- Restore basic seed data (original 5 banks)
INSERT INTO valid_institutions (name, official_domains, logo_url) VALUES
    ('Bank Central Asia', ARRAY['klikbca.com', 'bca.co.id', 'm-bca.com'], 'https://www.bca.co.id/-/media/Feature/Report/Image/2020/12/14/10/09/bca_logo_2020_id.ashx'),
    ('Bank Mandiri', ARRAY['bankmandiri.co.id', 'livin.id'], 'https://www.bankmandiri.co.id/documents/37271183/37631831/logo_mandiri.png'),
    ('Bank Rakyat Indonesia', ARRAY['bri.co.id', 'ib.bri.co.id'], 'https://bri.co.id/o/bri-corporate-theme/images/logo.png'),
    ('Bank Negara Indonesia', ARRAY['bni.co.id', 'bni46.co.id'], 'https://www.bni.co.id/Portals/0/LOGO%20BNI%2046%20HORIZONTAL%20TRANSPARENT.png'),
    ('Bank CIMB Niaga', ARRAY['cimb.co.id', 'cimbniaga.co.id', 'octoclicks.co.id'], 'https://www.cimb.co.id/content/dam/cimb/logo/CIMB-Logo.png')
ON CONFLICT DO NOTHING;

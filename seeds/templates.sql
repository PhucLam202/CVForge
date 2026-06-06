INSERT INTO templates (code, name, description, preview_image_url, supported_colors, is_active)
VALUES
    ('modern-01', 'Modern', 'Modern CV layout for tech roles', '/templates/modern-01.png', '["blue", "green", "purple", "black"]'::jsonb, true),
    ('classic-01', 'Classic', 'Classic CV layout for traditional roles', '/templates/classic-01.png', '["black", "blue"]'::jsonb, true),
    ('minimal-01', 'Minimal', 'Minimal CV layout for focused content', '/templates/minimal-01.png', '["black", "gray", "blue"]'::jsonb, true),
    ('developer-01', 'Developer', 'Developer-focused CV layout with project emphasis', '/templates/developer-01.png', '["blue", "green", "orange"]'::jsonb, true)
ON CONFLICT (code) DO UPDATE SET
    name = EXCLUDED.name,
    description = EXCLUDED.description,
    preview_image_url = EXCLUDED.preview_image_url,
    supported_colors = EXCLUDED.supported_colors,
    is_active = EXCLUDED.is_active,
    updated_at = NOW();

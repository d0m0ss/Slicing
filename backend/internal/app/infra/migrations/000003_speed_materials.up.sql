INSERT INTO materials (id, name, sheet_length, sheet_width, thickness, step_height, price_per_sheet, created_at, updated_at)
VALUES
    (gen_random_uuid(),'acrylic_12mm', 3680, 760, 12, 920, 50.00, now(), now()),
    (gen_random_uuid(),'quartz_a_20mm', 3200, 1600, 20, 800, 200.00, now(), now()),
    (gen_random_uuid(),'quartz_b_20mm', 3000, 1400, 20, 700, 180.00, now(), now())
    ON CONFLICT (name) DO UPDATE
                              SET sheet_length = EXCLUDED.sheet_length,
                              sheet_width = EXCLUDED.sheet_width,
                              thickness = EXCLUDED.thickness,
                              step_height = EXCLUDED.step_height,
                              price_per_sheet = EXCLUDED.price_per_sheet,
                              updated_at = now();
-- +goose Up
INSERT INTO categories (slug, path, name, sort_order) VALUES
    ('protein',                       'protein',                       'Protein',                         1),
    ('build-muscle',                  'build-muscle',                  'Build Muscle',                    2),
    ('energy-endurance',              'energy-endurance',              'Energy & Endurance',              3),
    ('fat-burners-muscle-definition', 'fat-burners-muscle-definition', 'Fat Burners & Muscle Definition', 4),
    ('pre-intra-post-workout',        'pre-intra-post-workout',        'Pre-, Intra & Post-Workout',      5),
    ('athletes-health',               'athletes-health',               'Athlete''s Health',               6),
    ('doping-free-certified',         'doping-free-certified',         'Doping-Free Certified',           7),
    ('fitness-equipment',             'fitness-equipment',             'Fitness Equipment',               8);

INSERT INTO categories (parent_id, slug, path, name, sort_order)
SELECT parent.id, v.slug, parent.path || '/' || v.slug, v.name, v.sort_order
FROM (VALUES
    ('protein', 'whey-protein',                'Whey Protein',                  1),
    ('protein', 'whey-isolate-native-whey',    'Whey Isolate & Native Whey',    2),
    ('protein', 'whey-protein-hydrolysate',    'Whey Protein Hydrolysate',      3),
    ('protein', 'clear-whey-protein',          'Clear Whey Protein',            4),
    ('protein', 'vegetable-protein',           'Vegetable Protein',             5),
    ('protein', 'casein-slow-release-protein', 'Casein & Slow-Release Protein', 6),
    ('protein', 'mass-gainers',                'Mass Gainers',                  7),
    ('protein', 'egg-beef-protein',            'Egg & Beef Protein',            8),
    ('protein', 'collagen',                    'Collagen',                      9),
    ('protein', 'diet-protein',                'Diet Protein',                  10),
    ('protein', 'protein-bars',                'Protein Bars',                  11),
    ('protein', 'protein-snacks',              'Protein Snacks',                12),
    ('protein', 'protein-food',                'Protein Food',                  13),

    ('build-muscle', 'creatine',              'Creatine',                       1),
    ('build-muscle', 'whey-protein',          'Whey Protein',                   2),
    ('build-muscle', 'mass-gainers',          'Mass Gainers',                   3),
    ('build-muscle', 'testosterone-boosters', 'Testosterone Boosters',          4),
    ('build-muscle', 'amino-acids',           'Amino Acids',                    5),
    ('build-muscle', 'eaas',                  'EAAs (Essential Amino Acids)',   6),
    ('build-muscle', 'bcaas',                 'BCAAs',                          7),
    ('build-muscle', 'glutamine',             'Glutamine',                      8),
    ('build-muscle', 'carbohydrates',         'Carbohydrates',                  9),

    ('energy-endurance', 'creatine',                    'Creatine',                      1),
    ('energy-endurance', 'caffeine',                    'Caffeine',                      2),
    ('energy-endurance', 'energy-bars',                 'Energy Bars',                   3),
    ('energy-endurance', 'energy-gels',                 'Energy Gels',                   4),
    ('energy-endurance', 'energy-drinks',               'Energy Drinks',                 5),
    ('energy-endurance', 'electrolyte-isotonic-drinks', 'Electrolyte & Isotonic Drinks', 6),
    ('energy-endurance', 'l-carnitine',                 'L-Carnitine',                   7),
    ('energy-endurance', 'carbohydrates',               'Carbohydrates',                 8),
    ('energy-endurance', 'pre-intra-post-workout',      'Pre-, Intra & Post-Workout',    9),

    ('fat-burners-muscle-definition', 'zero-diet-products',         'Zero & Diet Products',       1),
    ('fat-burners-muscle-definition', 'thermogenics',               'Thermogenics',               2),
    ('fat-burners-muscle-definition', 'stimulant-free-fat-burners', 'Stimulant-Free Fat Burners', 3),
    ('fat-burners-muscle-definition', 'l-carnitine',                'L-Carnitine',                4),
    ('fat-burners-muscle-definition', 'cla',                        'CLA',                        5),
    ('fat-burners-muscle-definition', 'appetite-control',           'Appetite Control',           6),
    ('fat-burners-muscle-definition', 'carb-blockers',              'Carb Blockers',              7),
    ('fat-burners-muscle-definition', 'diuretics-detox',            'Diuretics & Detox',          8),
    ('fat-burners-muscle-definition', 'fat-burning-creams',         'Fat-Burning Creams',         9),

    ('pre-intra-post-workout', 'pre-workout-nitric-oxide', 'Pre-Workout & Nitric Oxide', 1),
    ('pre-intra-post-workout', 'intra-workout',            'Intra-Workout',              2),
    ('pre-intra-post-workout', 'post-workout',             'Post-Workout',               3),

    ('athletes-health', 'vitamins-minerals',      'Vitamins & Minerals',         1),
    ('athletes-health', 'joints-cartilage-bones', 'Joints, Cartilage & Bones',   2),
    ('athletes-health', 'omega-3-fatty-acids',    'Omega-3 & Other Fatty Acids', 3),
    ('athletes-health', 'antioxidants-herbs',     'Antioxidants & Herbs',        4),

    ('fitness-equipment', 'shakers-bottles', 'Shakers & Bottles', 1),
    ('fitness-equipment', 'gym-lunch-bags',  'Gym & Lunch Bags',  2),
    ('fitness-equipment', 'pill-organizers', 'Pill Organizers',   3)
) AS v (parent_path, slug, name, sort_order)
JOIN categories parent ON parent.path = v.parent_path;

-- +goose Down
DELETE FROM categories
WHERE parent_id IN (SELECT id FROM categories WHERE path IN (
    'protein', 'build-muscle', 'energy-endurance', 'fat-burners-muscle-definition',
    'pre-intra-post-workout', 'athletes-health', 'doping-free-certified', 'fitness-equipment'));
DELETE FROM categories WHERE path IN (
    'protein', 'build-muscle', 'energy-endurance', 'fat-burners-muscle-definition',
    'pre-intra-post-workout', 'athletes-health', 'doping-free-certified', 'fitness-equipment');

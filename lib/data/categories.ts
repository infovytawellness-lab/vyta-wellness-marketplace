import type { Category, SubCategory } from "@/lib/types/categories";

/** Product categories shown in the products sidebar. Each one has its own page at
 *  /products/[categoryId], and each sub category at /products/[categoryId]/[subCategoryId]. */
export const productCategories: Category[] = [
  {
    id: "protein",
    name: "Protein",
    subCategories: [
      { id: "protein-whey-protein", name: "Whey Protein" },
      { id: "protein-whey-isolate-native-whey", name: "Whey Isolate & Native Whey" },
      { id: "protein-whey-protein-hydrolysate", name: "Whey Protein Hydrolysate" },
      { id: "protein-clear-whey-protein", name: "Clear Whey Protein" },
      { id: "protein-vegetable-protein", name: "Vegetable Protein" },
      { id: "protein-casein-slow-release-protein", name: "Casein & Slow-Release Protein" },
      { id: "protein-mass-gainers", name: "Mass Gainers" },
      { id: "protein-egg-beef-protein", name: "Egg & Beef Protein" },
      { id: "protein-collagen", name: "Collagen" },
      { id: "protein-diet-protein", name: "Diet Protein" },
      { id: "protein-protein-bars", name: "Protein Bars" },
      { id: "protein-protein-snacks", name: "Protein Snacks" },
      { id: "protein-protein-food", name: "Protein Food" },
    ],
  },
  {
    id: "build-muscle",
    name: "Build Muscle",
    subCategories: [
      { id: "build-muscle-creatine", name: "Creatine" },
      { id: "build-muscle-whey-protein", name: "Whey Protein" },
      { id: "build-muscle-mass-gainers", name: "Mass Gainers" },
      { id: "build-muscle-testosterone-boosters", name: "Testosterone Boosters" },
      { id: "build-muscle-amino-acids", name: "Amino Acids" },
      { id: "build-muscle-eaas", name: "EAAs (Essential Amino Acids)" },
      { id: "build-muscle-bcaas", name: "BCAAs" },
      { id: "build-muscle-glutamine", name: "Glutamine" },
      { id: "build-muscle-carbohydrates", name: "Carbohydrates" },
    ],
  },
  {
    id: "energy-endurance",
    name: "Energy & Endurance",
    subCategories: [
      { id: "energy-endurance-creatine", name: "Creatine" },
      { id: "energy-endurance-caffeine", name: "Caffeine" },
      { id: "energy-endurance-energy-bars", name: "Energy Bars" },
      { id: "energy-endurance-energy-gels", name: "Energy Gels" },
      { id: "energy-endurance-energy-drinks", name: "Energy Drinks" },
      { id: "energy-endurance-electrolyte-isotonic-drinks", name: "Electrolyte & Isotonic Drinks" },
      { id: "energy-endurance-l-carnitine", name: "L-Carnitine" },
      { id: "energy-endurance-carbohydrates", name: "Carbohydrates" },
      { id: "energy-endurance-pre-intra-post-workout", name: "Pre-, Intra & Post-Workout" },
    ],
  },
  {
    id: "fat-burners-muscle-definition",
    name: "Fat Burners & Muscle Definition",
    subCategories: [
      { id: "fat-burners-zero-diet-products", name: "Zero & Diet Products" },
      { id: "fat-burners-thermogenics", name: "Thermogenics" },
      { id: "fat-burners-stimulant-free-fat-burners", name: "Stimulant-Free Fat Burners" },
      { id: "fat-burners-l-carnitine", name: "L-Carnitine" },
      { id: "fat-burners-cla", name: "CLA" },
      { id: "fat-burners-appetite-control", name: "Appetite Control" },
      { id: "fat-burners-carb-blockers", name: "Carb Blockers" },
      { id: "fat-burners-diuretics-detox", name: "Diuretics & Detox" },
      { id: "fat-burners-fat-burning-creams", name: "Fat-Burning Creams" },
    ],
  },
  {
    id: "pre-intra-post-workout",
    name: "Pre-, Intra & Post-Workout",
    subCategories: [
      { id: "workout-pre-workout-nitric-oxide", name: "Pre-Workout & Nitric Oxide" },
      { id: "workout-intra-workout", name: "Intra-Workout" },
      { id: "workout-post-workout", name: "Post-Workout" },
    ],
  },
  {
    id: "athletes-health",
    name: "Athlete's Health",
    subCategories: [
      { id: "athletes-health-vitamins-minerals", name: "Vitamins & Minerals" },
      { id: "athletes-health-joints-cartilage-bones", name: "Joints, Cartilage & Bones" },
      { id: "athletes-health-omega-3-fatty-acids", name: "Omega-3 & Other Fatty Acids" },
      { id: "athletes-health-antioxidants-herbs", name: "Antioxidants & Herbs" },
    ],
  },
  {
    id: "doping-free-certified",
    name: "Doping-Free Certified",
    subCategories: [],
  },
  {
    id: "fitness-equipment",
    name: "Fitness Equipment",
    subCategories: [
      { id: "fitness-equipment-shakers-bottles", name: "Shakers & Bottles" },
      { id: "fitness-equipment-gym-lunch-bags", name: "Gym & Lunch Bags" },
      { id: "fitness-equipment-pill-organizers", name: "Pill Organizers" },
    ],
  },
];

export function findCategory(categoryId: string): Category | undefined {
  return productCategories.find((category) => category.id === categoryId);
}

export function findSubCategory(
  categoryId: string,
  subCategoryId: string,
): { category: Category; subCategory: SubCategory } | undefined {
  const category = findCategory(categoryId);
  const subCategory = category?.subCategories.find((sub) => sub.id === subCategoryId);
  return category && subCategory ? { category, subCategory } : undefined;
}

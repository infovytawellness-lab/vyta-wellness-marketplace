/**
 * NO LONGER USED. Categories now come from the API: see getCategoryTree(), findCategory() and
 * findSubCategory() in lib/api/products.ts. This dummy data is kept for reference only.
 */
import type { Category, SubCategory } from "@/lib/types/categories";

/** Product categories shown in the products sidebar. Each one has its own page at
 *  /products/[categoryId], and each sub category at /products/[categoryId]/[subCategoryId]. */
export const productCategories: Category[] = [
  {
    id: "protein",
    name: "Protein",
    subCategories: [
      { 
        id: "protein-whey-protein", 
        name: "Whey Protein", 
        products: [
          {
            id: "real-whay",
            name: "Real Whay",
            mainImgUrl: "/product-images/whay-protien/protien/real-whay/real-whay-main.png",
            hoverImgUrl: "/product-images/whay-protien/protien/real-whay/real-whay-hover.png",
          },
          {
            id: "supreme-whay",
            name: "Supreme Whay",
            mainImgUrl: "/product-images/whay-protien/protien/supreme-whay/supreme-whay-main.png",
            hoverImgUrl: "/product-images/whay-protien/protien/supreme-whay/supreme-whay-hover.png",
          },
        ] 
      },
      { id: "protein-whey-isolate-native-whey", name: "Whey Isolate & Native Whey", products: [] },
      { id: "protein-whey-protein-hydrolysate", name: "Whey Protein Hydrolysate", products: [] },
      { id: "protein-clear-whey-protein", name: "Clear Whey Protein", products: [] },
      { id: "protein-vegetable-protein", name: "Vegetable Protein", products: [] },
      { id: "protein-casein-slow-release-protein", name: "Casein & Slow-Release Protein", products: [] },
      { id: "protein-mass-gainers", name: "Mass Gainers", products: [] },
      { id: "protein-egg-beef-protein", name: "Egg & Beef Protein", products: [] },
      { id: "protein-collagen", name: "Collagen", products: [] },
      { id: "protein-diet-protein", name: "Diet Protein", products: [] },
      { id: "protein-protein-bars", name: "Protein Bars", products: [] },
      { id: "protein-protein-snacks", name: "Protein Snacks", products: [] },
      { id: "protein-protein-food", name: "Protein Food", products: [] },
    ],
  },
  {
    id: "build-muscle",
    name: "Build Muscle",
    subCategories: [
      { id: "build-muscle-creatine", name: "Creatine", products: [] },
      { id: "build-muscle-whey-protein", name: "Whey Protein", products: [] },
      { id: "build-muscle-mass-gainers", name: "Mass Gainers", products: [] },
      { id: "build-muscle-testosterone-boosters", name: "Testosterone Boosters", products: [] },
      { id: "build-muscle-amino-acids", name: "Amino Acids", products: [] },
      { id: "build-muscle-eaas", name: "EAAs (Essential Amino Acids)", products: [] },
      { id: "build-muscle-bcaas", name: "BCAAs", products: [] },
      { id: "build-muscle-glutamine", name: "Glutamine", products: [] },
      { id: "build-muscle-carbohydrates", name: "Carbohydrates", products: [] },
    ],
  },
  {
    id: "energy-endurance",
    name: "Energy & Endurance",
    subCategories: [
      { id: "energy-endurance-creatine", name: "Creatine", products: [] },
      { id: "energy-endurance-caffeine", name: "Caffeine", products: [] },
      { id: "energy-endurance-energy-bars", name: "Energy Bars", products: [] },
      { id: "energy-endurance-energy-gels", name: "Energy Gels", products: [] },
      { id: "energy-endurance-energy-drinks", name: "Energy Drinks", products: [] },
      { id: "energy-endurance-electrolyte-isotonic-drinks", name: "Electrolyte & Isotonic Drinks", products: [] },
      { id: "energy-endurance-l-carnitine", name: "L-Carnitine", products: [] },
      { id: "energy-endurance-carbohydrates", name: "Carbohydrates", products: [] },
      { id: "energy-endurance-pre-intra-post-workout", name: "Pre-, Intra & Post-Workout", products: [] },
    ],
  },
  {
    id: "fat-burners-muscle-definition",
    name: "Fat Burners & Muscle Definition",
    subCategories: [
      { id: "fat-burners-zero-diet-products", name: "Zero & Diet Products", products: [] },
      { id: "fat-burners-thermogenics", name: "Thermogenics", products: [] },
      { id: "fat-burners-stimulant-free-fat-burners", name: "Stimulant-Free Fat Burners", products: [] },
      { id: "fat-burners-l-carnitine", name: "L-Carnitine", products: [] },
      { id: "fat-burners-cla", name: "CLA", products: [] },
      { id: "fat-burners-appetite-control", name: "Appetite Control", products: [] },
      { id: "fat-burners-carb-blockers", name: "Carb Blockers", products: [] },
      { id: "fat-burners-diuretics-detox", name: "Diuretics & Detox", products: [] },
      { id: "fat-burners-fat-burning-creams", name: "Fat-Burning Creams", products: [] },
    ],
  },
  {
    id: "pre-intra-post-workout",
    name: "Pre-, Intra & Post-Workout",
    subCategories: [
      { id: "workout-pre-workout-nitric-oxide", name: "Pre-Workout & Nitric Oxide", products: [] },
      { id: "workout-intra-workout", name: "Intra-Workout", products: [] },
      { id: "workout-post-workout", name: "Post-Workout", products: [] },
    ],
  },
  {
    id: "athletes-health",
    name: "Athlete's Health",
    subCategories: [
      { id: "athletes-health-vitamins-minerals", name: "Vitamins & Minerals", products: [] },
      { id: "athletes-health-joints-cartilage-bones", name: "Joints, Cartilage & Bones", products: [] },
      { id: "athletes-health-omega-3-fatty-acids", name: "Omega-3 & Other Fatty Acids", products: [] },
      { id: "athletes-health-antioxidants-herbs", name: "Antioxidants & Herbs", products: [] },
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
      { id: "fitness-equipment-shakers-bottles", name: "Shakers & Bottles", products: [] },
      { id: "fitness-equipment-gym-lunch-bags", name: "Gym & Lunch Bags", products: [] },
      { id: "fitness-equipment-pill-organizers", name: "Pill Organizers", products: [] },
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

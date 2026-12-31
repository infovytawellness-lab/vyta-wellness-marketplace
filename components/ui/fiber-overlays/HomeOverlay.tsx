"use client";

import { useEffect, useState, type CSSProperties } from "react";
import Image from "next/image";
import Link from "next/link";
import { motion, AnimatePresence } from "framer-motion";
import { AiOutlineArrowLeft, AiOutlineArrowRight, AiOutlineCheck, AiOutlineShopping, AiOutlineShoppingCart } from 'react-icons/ai';
import { useSnapshot } from 'valtio';
import { FlavorStory } from "@/components/home/FlavorStory";
import AccountButton from "@/components/products/AccountButton";
import CartButton from "@/components/products/CartButton";
import { ROUTES } from "@/lib/constants/routes";
import { useCartStore } from "@/lib/store/cartStore";
import { homeProduct, state } from "@/lib/store/homeStore";
import "./HomeOverlay.css";


export const HomeOverlay = () => {

    const snap = useSnapshot(state);
    const transition = { type: "spring", duration: 0.8 } as const;
    const config = {
        initial: { x: -100, opacity: 0, transition: { ...transition, delay: 0.5 } },
        animate: { x: 0, opacity: 1, transition: { ...transition, delay: 0 } },
        exit: { x: -100, opacity: 0, transition: { ...transition, delay: 0 } },
      };

  return (
    <div style={{
        position: "absolute",
        top: 0,
        left: 0,
        width: "100%",
        height: "100%",
        pointerEvents: "none",
        // The dust of FlavorStory starts off screen: without this, phones make the page wider.
        overflow: "clip",
      }}>
       <motion.header
              className="header--container"
              initial={{ opacity: 0, y: -100 }}
              animate={{ opacity: 1, y: 0 }}
              transition={transition}
              >
        <Image
          src="/svg/vita-logo.svg"
          alt="Vita logo"
          width={140}
          height={51}
          priority
          className="header--logo"
        />
        <div className="header--actions">
          {/* Slides aside when GO BACK appears. The overlay ignores the pointer, so turn it
              back on for the account and cart buttons. */}
          <motion.div
            layout="position"
            className="header--shop-actions"
            style={{ pointerEvents: "auto", "--flavor-color": snap.curBackdropColor } as CSSProperties}
            transition={transition}
          >
            <AccountButton size="large" />
            <CartButton size="large" />
          </motion.div>
          <AnimatePresence mode="popLayout" initial={false}>
            {!snap.intro && (
              <motion.div
                key="go-back"
                initial={{ x: 100, opacity: 0 }}
                animate={{ x: 0, opacity: 1 }}
                exit={{ x: 100, opacity: 0 }}
                transition={transition}
              >
                <button
                  type="button"
                  className="exit go-back--home"
                  style={{ background: snap.curBackdropColor }}
                  aria-label="Go back"
                  onClick={() => (state.intro = true)}
                >
                  <span>GO BACK</span>
                  <AiOutlineArrowLeft size="1.3em" />
                </button>
              </motion.div>
            )}
          </AnimatePresence>
        </div>
       </motion.header>
       <AnimatePresence>
          {snap.intro ? (
            <motion.section key="main" {...config}>
                <div className='section--container'>
                    <motion.div 
                      key="title"
                      initial={{ x: 100, opacity: 0 }}
                      animate={{ x: 0, opacity: 1 }}
                      transition={{
                        type: "spring",
                        damping: 5,
                        stiffness: 40,
                        restDelta: 0.001,
                        duration: 0.3,
                      }}
                      >
                        <h1>
                          LET&apos;S <br className="break-1" />
                          FUEL <br className="break-2" />
                          YOUR <br className="break-3" />
                          BEST.
                        </h1>
                    </motion.div>
                    <div className="support--content">
                      <motion.div 
                              key="p"
                              initial={{ y: 100, opacity: 0 }}
                              animate={{ y: 0, opacity: 1 }}
                              transition={{
                                            type: "spring",
                                            damping: 7,
                                            stiffness: 30,
                                            restDelta: 0.001,
                                            duration: 0.6,
                                            delay: 0.2,
                                            delayChildren: 0.2,
                                        }}
                            >
                      <p>
                      Discover the perfect supplements to support your health and fitness goals.{" "}
                      <strong>Fuel your body, boost your performance</strong>, and take the next
                      step toward a healthier you.
                      </p>
                      <button 
                          className="shop--button"
                          style={{background: snap.curBackdropColor}}
                          onClick={()=>(state.intro = false)}
                          >
                        SHOP NOW <AiOutlineShopping size="1.3em" />
                      </button>
                      </motion.div>
                    </div>
                </div>
            </motion.section>
          ):(
            <motion.section key="custom" {...config}>
            <VitaProductSelection />
          </motion.section>
          )}
        </AnimatePresence>
    </div>
  )
}

// How long the "added to cart" confirmation stays.
const ADDED_MS = 2000;

const VitaProductSelection = () => {
  const snap = useSnapshot(state);
  const addItem = useCartStore((cart) => cart.addItem);
  const [isAdded, setIsAdded] = useState(false);

  useEffect(() => {
    if (!isAdded) return;
    const timer = setTimeout(() => setIsAdded(false), ADDED_MS);
    return () => clearTimeout(timer);
  }, [isAdded]);

  // Adds one bottle in the flavour that's currently selected.
  const handleAddToCart = () => {
    const { id, name, sizes, currency, flavors } = homeProduct;
    const size = sizes[0];
    const flavor = flavors.find((item) => item.color === state.curBackdropColor) ?? flavors[0];
    addItem({
      productId: id,
      sizeId: size.id,
      flavorId: flavor.id,
      name,
      sizeLabel: size.label,
      flavorName: flavor.name,
      imgUrl: flavor.posterUrl,
      unitPoints: size.points,
      unitPrice: size.price,
      currency,
      quantity: 1,
    });
    setIsAdded(true);
  };

  const selected = homeProduct.flavors.find(({ color }) => color === snap.curBackdropColor) ?? homeProduct.flavors[0];

  return (
    <div className="customizer">
        <AnimatePresence>
          <FlavorStory key={selected.id} flavor={selected} />
        </AnimatePresence>
        <div className="flavor-options" role="group" aria-label="Flavour">
          {homeProduct.flavors.map(({ id, name, color, spriteUrl }) => (
            <button
              key={id}
              type="button"
              className="flavor-option"
              style={{ "--flavor-color": color } as CSSProperties}
              aria-pressed={color === snap.curBackdropColor}
              onClick={() => {
                // Clicking the flavour that's already selected does nothing.
                if (color === state.curBackdropColor) return;
                // New flavour: HomeVideo finds the flavour with this color and cross-fades to its video.
                state.curBackdropColor = color;
              }}
            >
              <Image src={spriteUrl} alt="" width={128} height={128} className="flavor-option--sprite" />
              <span>{name}</span>
            </button>
          ))}
        </div>
        <div className="home-actions" style={{ "--flavor-color": snap.curBackdropColor } as CSSProperties}>
          <button
            type="button"
            className="exit add-to-cart--home"
            style={{ background: snap.curBackdropColor }}
            onClick={handleAddToCart}
          >
            <span aria-live="polite">{isAdded ? "ADDED TO CART" : "ADD TO CART"}</span>
            {isAdded ? <AiOutlineCheck size="1.3em" /> : <AiOutlineShoppingCart size="1.3em" />}
          </button>
          <Link href={ROUTES.products} className="go-products--home">
            GO PRODUCTS <AiOutlineArrowRight size="1.3em" aria-hidden />
          </Link>
        </div>
    </div>
  )
}
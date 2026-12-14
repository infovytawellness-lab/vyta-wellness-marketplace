"use client";

import Image from "next/image";
import { motion, AnimatePresence } from "framer-motion";
import { AiOutlineArrowLeft, AiOutlineShopping } from 'react-icons/ai';
import { useSnapshot } from 'valtio';
import { state } from "@/lib/store/homeStore";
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
        <motion.div
           animate={{ x: snap.intro ? 0 : -200, opacity: snap.intro ? 1 : 1 }}
           transition={transition}
          >
        <AiOutlineShopping size="3em" />
        </motion.div>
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

const VitaProductSelection = () => {
  const snap = useSnapshot(state);

  return (
    <div className="customizer">
        <div className="color-options">
          {snap.colors.map((color) => (
            <div
              key={color}
              className={`circle`}
              style={{ background: color, pointerEvents: "auto" }}
              onClick={() => {
                // Clicking the flavour that's already selected does nothing (no spin, no swap).
                if (color === state.curBackdropColor) return;
                // New flavour: update the backdrop color (also tells VitaPeachBottle which label texture
                // to show, because colors[i] matches vitaProductTextures[i]) and bump spinTrigger so the
                // bottle plays its spin -> fade out -> swap texture -> fade in animation.
                state.curBackdropColor = color;
                state.spinTrigger++;
              }}
            ></div>
          ))}
        </div>
        <button
          className="exit"
          style={{ background: snap.curBackdropColor }}
          onClick={() => (state.intro = true)}
        >
          GO BACK
          <AiOutlineArrowLeft size="1.3em" />
        </button>
    </div>
  )
}
"use client";

import { useSnapshot } from 'valtio';
import { state } from "@/lib/store/homeStore";
import { AiOutlineShopping } from 'react-icons/ai';

const HomeOverlay = () => {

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
       <header style={{y: 0}}>
        Vita Web
        <div>
        <AiOutlineShopping size="3em" />
        </div>
       </header>
          {snap.intro ? (
            <section key="main">
                <div className='section--container'>
                    <div 
                      key="title"
                      style={{
                        x: 0,
                        opacity: 1
                      }}>
                        <h1> LET'S GET IT.</h1>
                    </div>
                    <div className="support--content">
                      <div key="p" style={{y: 0, opacity: 1}}>
                      <p>
                      Discover the perfect supplements to support your health and fitness goals.{" "}
                      <strong>Fuel your body, boost your performance</strong>, and take the next
                      step toward a healthier you.
                      </p>
                      <button style={{background: snap.curBackdropColor}}>
                        SHOP NOW <AiOutlineShopping size="1.3em" />
                      </button>
                      </div>
                    </div>
                </div>
            </section>
          ):(
           <div>OK</div>
          )}
    </div>
  )
}

export default HomeOverlay
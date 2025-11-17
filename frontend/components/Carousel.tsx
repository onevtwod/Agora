'use client';

import { useEffect, useState, useRef } from 'react';
import { motion, PanInfo, useMotionValue, useTransform, Transition } from 'motion/react';
import Link from 'next/link';
import React, { JSX } from 'react';

export interface CarouselItem {
  title: string;
  description: string;
  id: number;
  icon: React.ReactNode;
  image?: string;
  link?: string;
}

export interface CarouselProps {
  items?: CarouselItem[];
  baseWidth?: number;
  autoplay?: boolean;
  autoplayDelay?: number;
  pauseOnHover?: boolean;
  loop?: boolean;
  round?: boolean;
  className?: string;
  containerClassName?: string;
}

// Default icons as SVG components
const FileTextIcon = ({ className }: { className?: string }) => (
  <svg className={className} fill="none" stroke="currentColor" viewBox="0 0 24 24">
    <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M9 12h6m-6 4h6m2 5H7a2 2 0 01-2-2V5a2 2 0 012-2h5.586a1 1 0 01.707.293l5.414 5.414a1 1 0 01.293.707V19a2 2 0 01-2 2z" />
  </svg>
);

const CircleIcon = ({ className }: { className?: string }) => (
  <svg className={className} fill="none" stroke="currentColor" viewBox="0 0 24 24">
    <circle cx="12" cy="12" r="10" strokeWidth={2} />
  </svg>
);

const LayersIcon = ({ className }: { className?: string }) => (
  <svg className={className} fill="none" stroke="currentColor" viewBox="0 0 24 24">
    <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M19 11H5m14 0a2 2 0 012 2v6a2 2 0 01-2 2H5a2 2 0 01-2-2v-6a2 2 0 012-2m14 0V9a2 2 0 00-2-2M5 11V9a2 2 0 012-2m0 0V5a2 2 0 012-2h6a2 2 0 012 2v2M7 7h10" />
  </svg>
);

const LayoutIcon = ({ className }: { className?: string }) => (
  <svg className={className} fill="none" stroke="currentColor" viewBox="0 0 24 24">
    <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M4 5a1 1 0 011-1h4a1 1 0 011 1v7a1 1 0 01-1 1H5a1 1 0 01-1-1V5zM14 5a1 1 0 011-1h4a1 1 0 011 1v7a1 1 0 01-1 1h-4a1 1 0 01-1-1V5zM4 16a1 1 0 011-1h4a1 1 0 011 1v3a1 1 0 01-1 1H5a1 1 0 01-1-1v-3zM14 16a1 1 0 011-1h4a1 1 0 011 1v3a1 1 0 01-1 1h-4a1 1 0 01-1-1v-3z" />
  </svg>
);

const CodeIcon = ({ className }: { className?: string }) => (
  <svg className={className} fill="none" stroke="currentColor" viewBox="0 0 24 24">
    <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M10 20l4-16m4 4l4 4-4 4M6 16l-4-4 4-4" />
  </svg>
);

const DEFAULT_ITEMS: CarouselItem[] = [
  {
    title: 'Secure Payments',
    description: 'Shop with confidence using blockchain technology. All transactions are encrypted and decentralized.',
    id: 1,
    icon: <FileTextIcon className="h-[16px] w-[16px] text-white" />
  },
  {
    title: 'Fast Transactions',
    description: 'Experience lightning-fast cryptocurrency payments with low transaction fees.',
    id: 2,
    icon: <CircleIcon className="h-[16px] w-[16px] text-white" />
  },
  {
    title: 'Wide Selection',
    description: 'Browse thousands of products from verified sellers around the world.',
    id: 3,
    icon: <LayersIcon className="h-[16px] w-[16px] text-white" />
  },
  {
    title: 'Best Deals',
    description: 'Discover exclusive deals and promotions available only on Agora marketplace.',
    id: 4,
    icon: <LayoutIcon className="h-[16px] w-[16px] text-white" />
  },
  {
    title: '24/7 Support',
    description: 'Our support team is available around the clock to help you with any questions.',
    id: 5,
    icon: <CodeIcon className="h-[16px] w-[16px] text-white" />
  }
];

const DRAG_BUFFER = 0;
const VELOCITY_THRESHOLD = 500;
const GAP = 16;
const SPRING_OPTIONS: Transition = { type: 'spring', stiffness: 300, damping: 30 };

function CarouselCard({ 
  item, 
  index, 
  x, 
  itemWidth, 
  trackItemOffset, 
  effectiveTransition, 
  round 
}: { 
  item: CarouselItem; 
  index: number;
  x: ReturnType<typeof useMotionValue<number>>;
  itemWidth: number;
  trackItemOffset: number;
  effectiveTransition: Transition;
  round: boolean;
}) {
  const range = [-(index + 1) * trackItemOffset, -index * trackItemOffset, -(index - 1) * trackItemOffset];
  const outputRange = [90, 0, -90];
  const rotateY = useTransform(x, range, outputRange, { clamp: false });

  const itemContent = (
    <motion.div
      className={`relative shrink-0 flex flex-col ${
        round
          ? 'items-center justify-center text-center bg-[var(--color-agora-dark-bg)] border-0'
          : 'items-start justify-between bg-gradient-to-br from-[var(--color-agora-green)]/20 to-[var(--color-agora-dark-bg)] border border-[var(--color-border)] rounded-xl'
      } overflow-hidden cursor-grab active:cursor-grabbing transition-all hover:shadow-lg`}
      style={{
        width: itemWidth,
        height: round ? itemWidth : '100%',
        rotateY: rotateY,
        ...(round && { borderRadius: '50%' })
      }}
      transition={effectiveTransition}
    >
      <div className={`${round ? 'p-0 m-0' : 'mb-4 p-5'}`}>
        <span className="flex h-10 w-10 items-center justify-center rounded-full bg-[var(--color-agora-green)]/20 border border-[var(--color-agora-green)]/30">
          {item.icon}
        </span>
      </div>
      <div className="p-5 flex-1 flex flex-col justify-between">
        <div>
          <div className="mb-2 font-bold text-lg text-[var(--color-text-primary)]">{item.title}</div>
          <p className="text-sm text-[var(--color-text-secondary)] leading-relaxed">{item.description}</p>
        </div>
      </div>
    </motion.div>
  );

  if (item.link) {
    return (
      <Link href={item.link}>
        {itemContent}
      </Link>
    );
  }
  return itemContent;
}

export default function Carousel({
  items = DEFAULT_ITEMS,
  baseWidth,
  autoplay = false,
  autoplayDelay = 3000,
  pauseOnHover = false,
  loop = false,
  round = false,
  className = '',
  containerClassName = ''
}: CarouselProps): JSX.Element {
  const containerPadding = 16;
  const [containerWidth, setContainerWidth] = useState<number>(baseWidth || 1200);
  
  useEffect(() => {
    if (!baseWidth && typeof window !== 'undefined') {
      const updateWidth = () => {
        const width = Math.min(window.innerWidth - 64, 1200);
        setContainerWidth(width);
      };
      updateWidth();
      window.addEventListener('resize', updateWidth);
      return () => window.removeEventListener('resize', updateWidth);
    }
  }, [baseWidth]);

  const effectiveBaseWidth = baseWidth || containerWidth;
  const itemWidth = effectiveBaseWidth - containerPadding * 2;
  const trackItemOffset = itemWidth + GAP;

  const carouselItems = loop ? [...items, items[0]] : items;
  const [currentIndex, setCurrentIndex] = useState<number>(0);
  const x = useMotionValue(0);
  const [isHovered, setIsHovered] = useState<boolean>(false);
  const [isResetting, setIsResetting] = useState<boolean>(false);

  const containerRef = useRef<HTMLDivElement>(null);
  useEffect(() => {
    if (pauseOnHover && containerRef.current) {
      const container = containerRef.current;
      const handleMouseEnter = () => setIsHovered(true);
      const handleMouseLeave = () => setIsHovered(false);
      container.addEventListener('mouseenter', handleMouseEnter);
      container.addEventListener('mouseleave', handleMouseLeave);
      return () => {
        container.removeEventListener('mouseenter', handleMouseEnter);
        container.removeEventListener('mouseleave', handleMouseLeave);
      };
    }
  }, [pauseOnHover]);

  useEffect(() => {
    if (autoplay && (!pauseOnHover || !isHovered)) {
      const timer = setInterval(() => {
        setCurrentIndex(prev => {
          if (prev === items.length - 1 && loop) {
            return prev + 1;
          }
          if (prev === carouselItems.length - 1) {
            return loop ? 0 : prev;
          }
          return prev + 1;
        });
      }, autoplayDelay);
      return () => clearInterval(timer);
    }
  }, [autoplay, autoplayDelay, isHovered, loop, items.length, carouselItems.length, pauseOnHover]);

  const effectiveTransition = isResetting ? { duration: 0 } : SPRING_OPTIONS;

  const handleAnimationComplete = () => {
    if (loop && currentIndex === carouselItems.length - 1) {
      setIsResetting(true);
      x.set(0);
      setCurrentIndex(0);
      setTimeout(() => setIsResetting(false), 50);
    }
  };

  const handleDragEnd = (_: MouseEvent | TouchEvent | PointerEvent, info: PanInfo): void => {
    const offset = info.offset.x;
    const velocity = info.velocity.x;
    if (offset < -DRAG_BUFFER || velocity < -VELOCITY_THRESHOLD) {
      if (loop && currentIndex === items.length - 1) {
        setCurrentIndex(currentIndex + 1);
      } else {
        setCurrentIndex(prev => Math.min(prev + 1, carouselItems.length - 1));
      }
    } else if (offset > DRAG_BUFFER || velocity > VELOCITY_THRESHOLD) {
      if (loop && currentIndex === 0) {
        setCurrentIndex(items.length - 1);
      } else {
        setCurrentIndex(prev => Math.max(prev - 1, 0));
      }
    }
  };

  const dragProps = loop
    ? {}
    : {
        dragConstraints: {
          left: -trackItemOffset * (carouselItems.length - 1),
          right: 0
        }
      };

  return (
    <div
      ref={containerRef}
      className={`relative overflow-hidden ${containerClassName}`}
    >
      <div
        className={`relative overflow-hidden p-4 ${
          round ? 'rounded-full border border-white' : 'rounded-2xl border border-[var(--color-border)]'
        } ${className}`}
        style={{
          width: baseWidth ? `${baseWidth}px` : '100%',
          ...(round && baseWidth && { height: `${baseWidth}px` })
        }}
      >
        <motion.div
          className="flex"
          drag="x"
          {...dragProps}
          style={{
            width: itemWidth,
            gap: `${GAP}px`,
            perspective: 1000,
            perspectiveOrigin: `${currentIndex * trackItemOffset + itemWidth / 2}px 50%`,
            x
          }}
          onDragEnd={handleDragEnd}
          animate={{ x: -(currentIndex * trackItemOffset) }}
          transition={effectiveTransition}
          onAnimationComplete={handleAnimationComplete}
        >
          {carouselItems.map((item, index) => (
            <CarouselCard 
              key={`${item.id}-${index}`} 
              item={item} 
              index={index}
              x={x}
              itemWidth={itemWidth}
              trackItemOffset={trackItemOffset}
              effectiveTransition={effectiveTransition}
              round={round}
            />
          ))}
        </motion.div>
        <div className={`flex w-full justify-center ${round ? 'absolute z-20 bottom-12 left-1/2 -translate-x-1/2' : ''}`}>
          <div className="mt-4 flex w-[150px] justify-between px-8">
            {items.map((_, index) => (
              <motion.div
                key={index}
                className={`h-2 w-2 rounded-full cursor-pointer transition-colors duration-150 ${
                  currentIndex % items.length === index
                    ? round
                      ? 'bg-white'
                      : 'bg-[var(--color-agora-green)]'
                    : round
                      ? 'bg-[#555]'
                      : 'bg-[var(--color-border)]'
                }`}
                animate={{
                  scale: currentIndex % items.length === index ? 1.2 : 1
                }}
                onClick={() => setCurrentIndex(index)}
                transition={{ duration: 0.15 }}
              />
            ))}
          </div>
        </div>
      </div>
    </div>
  );
}


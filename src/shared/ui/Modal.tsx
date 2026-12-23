'use client';

import { useCallback, useEffect, useId, useRef, type ReactNode } from 'react';
import { X } from 'lucide-react';

export type ModalSize = 'sm' | 'md' | 'lg';

function isPointerOutsideDialog(e: PointerEvent, dialog: HTMLDialogElement): boolean {
  const rect = dialog.getBoundingClientRect();
  return (
    e.clientX < rect.left ||
    e.clientX > rect.right ||
    e.clientY < rect.top ||
    e.clientY > rect.bottom
  );
}

export function Modal({
  title,
  subtitle,
  icon,
  size = 'md',
  closeLabel = 'Закрыть',
  children,
  onClose,
}: {
  title: string;
  subtitle?: string;
  icon?: ReactNode;
  size?: ModalSize;
  closeLabel?: string;
  children: ReactNode;
  onClose: () => void;
}) {
  const ref = useRef<HTMLDialogElement>(null);
  const closingRef = useRef(false);
  const onCloseRef = useRef(onClose);
  onCloseRef.current = onClose;

  const titleId = useId();
  const subtitleId = useId();

  const requestAnimatedClose = useCallback(() => {
    const dialog = ref.current;
    if (closingRef.current) return;
    closingRef.current = true;

    if (!dialog || !dialog.open) {
      onCloseRef.current();
      return;
    }

    const reducedMotion = window.matchMedia?.('(prefers-reduced-motion: reduce)').matches;
    if (reducedMotion) {
      dialog.close();
      onCloseRef.current();
      return;
    }

    dialog.setAttribute('data-closing', '');
    const animations = dialog.getAnimations ? dialog.getAnimations({ subtree: true }) : [];
    const finish = () => {
      dialog.removeAttribute('data-closing');
      if (dialog.open) dialog.close();
      onCloseRef.current();
    };

    if (animations.length === 0) {
      window.setTimeout(finish, 180);
      return;
    }

    void Promise.race([
      Promise.allSettled(animations.map((a) => a.finished)),
      new Promise<void>((resolve) => window.setTimeout(resolve, 220)),
    ]).then(finish);
  }, []);

  useEffect(() => {
    const dialog = ref.current;
    if (!dialog) return;
    closingRef.current = false;
    if (!dialog.open) {
      dialog.showModal();
    }

    const handleCancel = (e: Event) => {
      e.preventDefault();
      requestAnimatedClose();
    };

    const handleClose = () => {
      if (!closingRef.current) {
        closingRef.current = true;
        onCloseRef.current();
      }
    };

    dialog.addEventListener('cancel', handleCancel);
    dialog.addEventListener('close', handleClose);

    // Fallback for browsers without native <dialog closedby="any"> (e.g. Safari)
    const supportsClosedBy = 'closedBy' in HTMLDialogElement.prototype;
    let pressedOutside = false;

    const handlePointerDown = (e: PointerEvent) => {
      pressedOutside = isPointerOutsideDialog(e, dialog);
    };
    const handlePointerUp = (e: PointerEvent) => {
      if (pressedOutside && isPointerOutsideDialog(e, dialog)) {
        requestAnimatedClose();
      }
      pressedOutside = false;
    };

    if (!supportsClosedBy) {
      dialog.addEventListener('pointerdown', handlePointerDown);
      dialog.addEventListener('pointerup', handlePointerUp);
    }

    return () => {
      dialog.removeEventListener('cancel', handleCancel);
      dialog.removeEventListener('close', handleClose);
      if (!supportsClosedBy) {
        dialog.removeEventListener('pointerdown', handlePointerDown);
        dialog.removeEventListener('pointerup', handlePointerUp);
      }
      if (dialog.open) dialog.close();
    };
  }, [requestAnimatedClose]);

  const dialogExtraProps = { closedby: 'any' } as Record<string, string>;

  return (
    <dialog
      ref={ref}
      className={`modal modal_${size}`}
      aria-labelledby={titleId}
      aria-describedby={subtitle ? subtitleId : undefined}
      {...dialogExtraProps}
    >
      <div className="modal_shell">
        <div className="modal_handle" aria-hidden="true" />
        <header className="modal_top">
          <div className="modal_title_group">
            {icon && (
              <div className="modal_icon_badge" aria-hidden="true">
                {icon}
              </div>
            )}
            <div className="modal_title_text">
              <h2 id={titleId}>{title}</h2>
              {subtitle && (
                <p id={subtitleId} className="modal_header_subtitle">
                  {subtitle}
                </p>
              )}
            </div>
          </div>
          <button
            type="button"
            className="modal_close_btn"
            onClick={requestAnimatedClose}
            aria-label={closeLabel}
            title={closeLabel}
          >
            <X size={18} aria-hidden="true" />
          </button>
        </header>
        <div className="modal_body">{children}</div>
      </div>
    </dialog>
  );
}

import type { Receipt } from '@/shared/lib';
import { generatePrintableReceiptHtml, generateReceiptSvg } from './generator';

export type ReceiptDocOptions = {
  paymentMethod?: string;
  transactionId?: string;
};

export function downloadReceiptDoc(
  receipt: Receipt,
  mode: 'bill' | 'paid',
  options?: ReceiptDocOptions,
): void {
  if (mode === 'bill' && receipt.fileData && receipt.fileData.startsWith('data:application/pdf')) {
    const link = document.createElement('a');
    link.href = receipt.fileData;
    link.download =
      receipt.fileName || `Schet_na_oplatu_${receipt.period}_${receipt.account || '0000'}.pdf`;
    document.body.appendChild(link);
    link.click();
    document.body.removeChild(link);
    return;
  }
  const svg = generateReceiptSvg({
    receipt,
    mode,
    paymentMethod: options?.paymentMethod,
    transactionId: options?.transactionId,
  });
  const link = document.createElement('a');
  link.href = svg;
  const prefix = mode === 'paid' ? 'Oplacheno' : 'Schet_na_oplatu';
  link.download = `${prefix}_${receipt.period}_${receipt.account || '0000'}.svg`;
  document.body.appendChild(link);
  link.click();
  document.body.removeChild(link);
}

export function printReceiptDoc(
  receipt: Receipt,
  mode: 'bill' | 'paid',
  options?: ReceiptDocOptions,
): void {
  const html = generatePrintableReceiptHtml({
    receipt,
    mode,
    paymentMethod: options?.paymentMethod,
    transactionId: options?.transactionId,
  });
  const printWindow = window.open('', '_blank');
  if (printWindow) {
    printWindow.document.write(html);
    printWindow.document.close();
    printWindow.focus();
  }
}

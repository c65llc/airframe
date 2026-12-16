// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

export type SpecimenFormat = "svg" | "png" | "pdf";

/** A one-page PDF with an embedded already-rendered RGB JPEG. */
export function specimenPdf(jpeg: ArrayBuffer, width: number, height: number): Blob {
  const encode = new TextEncoder();
  const image = new Uint8Array(jpeg);
  const pageWidth = width * 0.75;
  const pageHeight = height * 0.75;
  const contents = `q\n${pageWidth} 0 0 ${pageHeight} 0 0 cm\n/Sheet Do\nQ\n`;
  const objects = [
    "<< /Type /Catalog /Pages 2 0 R >>",
    "<< /Type /Pages /Count 1 /Kids [3 0 R] >>",
    `<< /Type /Page /Parent 2 0 R /MediaBox [0 0 ${pageWidth} ${pageHeight}] /Resources << /XObject << /Sheet 4 0 R >> >> /Contents 5 0 R >>`,
    `<< /Type /XObject /Subtype /Image /Width ${width} /Height ${height} /ColorSpace /DeviceRGB /BitsPerComponent 8 /Filter /DCTDecode /Length ${image.byteLength} >>\nstream\n`,
    `<< /Length ${encode.encode(contents).length} >>\nstream\n${contents}endstream`,
  ];
  let length = 0;
  const parts: BlobPart[] = [];
  const write = (value: string | Uint8Array<ArrayBuffer>) => {
    const bytes = typeof value === "string" ? encode.encode(value) : value;
    parts.push(bytes);
    length += bytes.byteLength;
  };
  write("%PDF-1.4\n");
  const offsets = objects.map((record, index) => {
    const offset = length;
    write(`${index + 1} 0 obj\n${record}`);
    if (index === 3) {
      write(image);
      write("\nendstream");
    }
    write("\nendobj\n");
    return offset;
  });
  const start = length;
  const list = offsets.map((offset) => `${String(offset).padStart(10, "0")} 00000 n \n`).join("");
  write(`xref\n0 ${offsets.length + 1}\n0000000000 65535 f \n${list}trailer\n<< /Root 1 0 R /Size ${offsets.length + 1} >>\nstartxref\n${start}\n%%EOF\n`);
  return new Blob(parts, { type: "application/pdf" });
}

function canvasBlob(canvas: HTMLCanvasElement, type: string): Promise<Blob> {
  return new Promise((resolve, reject) => canvas.toBlob((blob) => {
    if (blob) resolve(blob);
    else reject(new Error("The image could not be encoded"));
  }, type, 0.98));
}

/** Export the already sanitized sheet shown in the viewport. */
export async function exportSpecimen(sheet: SVGSVGElement, format: SpecimenFormat): Promise<Blob> {
  const source = new XMLSerializer().serializeToString(sheet);
  if (format === "svg") return new Blob([source], { type: "image/svg+xml" });
  const width = Number(sheet.getAttribute("width"));
  const height = Number(sheet.getAttribute("height"));
  if (!Number.isInteger(width) || !Number.isInteger(height) || width < 1 || height < 1 || width * height > 32_000_000) {
    throw new Error("This sheet is too large to rasterize. Choose SVG export");
  }
  const image = new Image();
  image.src = `data:image/svg+xml;charset=utf-8,${encodeURIComponent(source)}`;
  await image.decode();
  const canvas = document.createElement("canvas");
  canvas.width = width;
  canvas.height = height;
  const context = canvas.getContext("2d", { alpha: false });
  if (!context) throw new Error("The browser could not prepare a canvas. Choose SVG export");
  context.fillStyle = "#fff";
  context.fillRect(0, 0, width, height);
  context.drawImage(image, 0, 0);
  if (format === "png") return canvasBlob(canvas, "image/png");
  const jpeg = await canvasBlob(canvas, "image/jpeg");
  return specimenPdf(await jpeg.arrayBuffer(), width, height);
}

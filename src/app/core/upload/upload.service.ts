import { HttpClient } from '@angular/common/http';
import { Injectable, inject } from '@angular/core';
import { firstValueFrom } from 'rxjs';
import { environment } from '../../../environments/environment';

interface PresignResponse {
  uploadUrl: string;
  key: string;
  publicUrl: string;
}

const MAX_SIZE_BYTES = 10 * 1024 * 1024; // 10 MB
const ALLOWED_TYPES = new Set(['image/jpeg', 'image/png', 'image/webp', 'image/gif']);
const JPEG_QUALITY = 0.92;

@Injectable({ providedIn: 'root' })
export class UploadService {
  private readonly http = inject(HttpClient);
  private readonly base = `${environment.apiUrl}/uploads`;

  /**
   * Validates a file before upload.
   * Returns an error message string, or null if the file is acceptable.
   */
  validate(file: File): string | null {
    if (!ALLOWED_TYPES.has(file.type)) {
      return 'Only JPEG, PNG, WebP or GIF images are allowed.';
    }
    if (file.size > MAX_SIZE_BYTES) {
      return 'Image must be smaller than 10 MB.';
    }
    return null;
  }

  /**
   * Uploads a photo and returns the permanent public URL.
   *
   * Two-step flow:
   *   1. Strip metadata           → re-encode the image so EXIF/GPS is removed
   *   2. POST /api/v1/uploads/presign  → backend returns a short-lived PUT URL
   *   3. PUT <presigned URL>           → browser uploads directly to MinIO
   *
   * The file never passes through the Go backend, keeping it lightweight.
   * fetch() is used instead of HttpClient to prevent the auth interceptor
   * from attaching cookies to the cross-origin MinIO request.
   */
  async uploadPhoto(file: File): Promise<string> {
    // Privacy: citizen photos (camera/phone) routinely embed GPS coordinates and
    // a capture timestamp in EXIF. Re-encoding the pixels through a canvas drops
    // ALL metadata before the image ever leaves the device. See Privacy Policy §3d.
    const clean = await this.stripMetadata(file);

    const { uploadUrl, publicUrl } = await firstValueFrom(
      this.http.post<PresignResponse>(`${this.base}/presign`, {
        filename: clean.name,
        contentType: clean.type,
        // The URL is signed for exactly this many bytes, so it must be the
        // size of the stripped file we actually PUT — not the original.
        size: clean.size,
      })
    );

    const res = await fetch(uploadUrl, {
      method: 'PUT',
      body: clean,
      // Must match the content type the presigned URL was signed for.
      headers: { 'Content-Type': clean.type },
    });

    if (!res.ok) {
      throw new Error(`Upload failed: ${res.status} ${res.statusText}`);
    }

    return publicUrl;
  }

  /**
   * Removes embedded metadata (EXIF, GPS, capture time, etc.) from an image by
   * decoding it and re-encoding the raw pixels through a canvas — the exported
   * blob carries no metadata at all.
   *
   * `createImageBitmap(..., { imageOrientation: 'from-image' })` bakes the EXIF
   * orientation into the pixels first, so the re-encoded image stays upright even
   * though the orientation tag is gone.
   *
   * Fails open: if anything goes wrong (or the browser can't decode the type) the
   * original file is returned so a report is never blocked by stripping. The
   * original still displays correctly because it keeps its own metadata.
   */
  private async stripMetadata(file: File): Promise<File> {
    // GIFs may be animated — a canvas re-encode would flatten them to a single
    // frame. GIFs don't carry EXIF GPS/orientation, so pass them through as-is.
    if (file.type === 'image/gif') return file;
    if (typeof createImageBitmap !== 'function' || typeof document === 'undefined') return file;

    try {
      // `any` opts: older lib.dom typings omit 'from-image' from the union.
      const opts: any = { imageOrientation: 'from-image' };
      const bitmap = await createImageBitmap(file, opts);

      const canvas = document.createElement('canvas');
      canvas.width = bitmap.width;
      canvas.height = bitmap.height;
      const ctx = canvas.getContext('2d');
      if (!ctx) {
        bitmap.close?.();
        return file;
      }
      ctx.drawImage(bitmap, 0, 0);
      bitmap.close?.();

      // Keep the source format where possible (PNG stays lossless). Fall back to
      // JPEG only if the browser can't export the source type (e.g. WebP on older
      // Safari) — that guarantees stripping still happens.
      const preferredType =
        file.type === 'image/png' || file.type === 'image/webp' ? file.type : 'image/jpeg';

      let blob = await this.canvasToBlob(canvas, preferredType);
      if (!blob && preferredType !== 'image/jpeg') {
        blob = await this.canvasToBlob(canvas, 'image/jpeg');
      }
      if (!blob) return file;

      // Backend keys files by contentType, so only the type must stay valid;
      // keep the original name when the type is unchanged, otherwise fix the ext.
      const name = blob.type === file.type ? file.name : this.renameForType(file.name, blob.type);
      return new File([blob], name, { type: blob.type, lastModified: Date.now() });
    } catch {
      return file;
    }
  }

  private canvasToBlob(canvas: HTMLCanvasElement, type: string): Promise<Blob | null> {
    return new Promise((resolve) => {
      canvas.toBlob((b) => resolve(b), type, type === 'image/png' ? undefined : JPEG_QUALITY);
    });
  }

  private renameForType(name: string, type: string): string {
    const ext = type === 'image/png' ? 'png' : type === 'image/webp' ? 'webp' : 'jpg';
    const base = name.replace(/\.[^./\\]+$/, '') || 'photo';
    return `${base}.${ext}`;
  }
}

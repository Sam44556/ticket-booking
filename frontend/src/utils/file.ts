const ALLOWED_IMAGE_TYPES = ['image/jpeg', 'image/png', 'image/webp'];
const MAX_INPUT_IMAGE_BYTES = 5 * 1024 * 1024; // 5 MB input
const MAX_OUTPUT_DATA_URL_LENGTH = 2 * 1024 * 1024; // ~1.5 MB binary
const MAX_IMAGE_DIMENSION = 1280;

function readFileAsDataURL(file: File): Promise<string> {
  return new Promise((resolve, reject) => {
    const reader = new FileReader();
    reader.onload = () => {
      if (typeof reader.result === 'string') {
        resolve(reader.result);
        return;
      }
      reject(new Error('Could not read the selected photo.'));
    };
    reader.onerror = () => reject(new Error('Could not read the selected photo.'));
    reader.readAsDataURL(file);
  });
}

function compressImageDataUrl(dataUrl: string): Promise<string> {
  return new Promise((resolve) => {
    if (typeof Image === 'undefined' || typeof document === 'undefined') {
      resolve(dataUrl);
      return;
    }

    const img = new Image();
    img.onload = () => {
      const scale = Math.min(1, MAX_IMAGE_DIMENSION / Math.max(img.width, img.height, 1));
      const width = Math.max(1, Math.round(img.width * scale));
      const height = Math.max(1, Math.round(img.height * scale));
      const canvas = document.createElement('canvas');
      canvas.width = width;
      canvas.height = height;
      const ctx = canvas.getContext('2d');
      if (!ctx) {
        resolve(dataUrl);
        return;
      }
      ctx.drawImage(img, 0, 0, width, height);
      const compressed = canvas.toDataURL('image/jpeg', 0.82);
      resolve(compressed.startsWith('data:image/') && compressed.length < dataUrl.length ? compressed : dataUrl);
    };
    img.onerror = () => resolve(dataUrl);
    img.src = dataUrl;
  });
}

export async function readVerificationImageFile(file: File): Promise<string> {
  if (!ALLOWED_IMAGE_TYPES.includes(file.type)) {
    throw new Error('Please upload a JPEG, PNG, or WebP photo.');
  }

  if (file.size > MAX_INPUT_IMAGE_BYTES) {
    throw new Error('Verification photo must be 5 MB or smaller.');
  }

  const rawDataUrl = await readFileAsDataURL(file);
  const result = file.size > 200 * 1024 ? await compressImageDataUrl(rawDataUrl) : rawDataUrl;

  if (result.length > MAX_OUTPUT_DATA_URL_LENGTH) {
    throw new Error('Compressed photo is still too large. Please choose a smaller image.');
  }

  return result;
}

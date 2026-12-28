import { useState, type ChangeEvent } from 'react';
import { readVerificationImageFile } from '../../utils/file';

interface VerificationPhotoFieldProps {
  id?: string;
  value: string;
  error?: string;
  onChange: (dataUrl: string) => void;
}

export function VerificationPhotoField({
  id = 'verification-photo',
  value,
  error,
  onChange,
}: VerificationPhotoFieldProps) {
  const [fileError, setFileError] = useState('');

  const handleFileChange = async (event: ChangeEvent<HTMLInputElement>) => {
    const file = event.target.files?.[0];
    if (!file) {
      setFileError('');
      onChange('');
      return;
    }

    try {
      const dataUrl = await readVerificationImageFile(file);
      setFileError('');
      onChange(dataUrl);
    } catch (err: unknown) {
      setFileError(err instanceof Error ? err.message : 'Invalid verification photo.');
      onChange('');
    }
  };

  const displayError = fileError || error;

  return (
    <div>
      <label htmlFor={id} className="block text-sm font-medium text-gray-700 mb-1">
        Legal Organization Verification Photo
      </label>
      <input
        id={id}
        type="file"
        accept="image/png,image/jpeg,image/webp"
        className="form-control"
        onChange={(event) => void handleFileChange(event)}
      />
      <p className="mt-1 text-xs text-gray-500">
        Upload a clear photo of your business license or registration document (JPEG, PNG, or WebP, max 5 MB).
      </p>
      {displayError && <p className="mt-1 text-sm text-red-600">{displayError}</p>}
      {value && (
        <div className="mt-2">
          <img
            src={value}
            alt="Organization verification preview"
            className="h-28 w-auto rounded-lg border border-gray-200 object-cover"
          />
        </div>
      )}
    </div>
  );
}

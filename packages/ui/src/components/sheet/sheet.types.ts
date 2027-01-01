import type { DialogProps } from '../dialog/dialog.types';
import type { SheetSide, SheetSize } from './sheet.variants';

/**
 * Props of docs/architecture/ui-form-inputs.md section 7.3. Shares Dialog's focus, Escape,
 * closeDisabled, and toaster-guard behavior while docking to the left or right edge.
 */
export type SheetProps = Omit<DialogProps, 'size'> & {
	side?: SheetSide;
	size?: SheetSize;
};

/**
 * `hlmInput` — the platform's text-input primitive. Since phase 1 of the
 * spartan/ui migration this IS spartan's helm input (`@spartan-ng/helm/input`,
 * generated into src/app/ui/helm and re-skinned to the design tokens): brain's
 * `BrnInput` supplies the id / aria-invalid / field-control wiring, the helm
 * recipe supplies the token styling. Feature code keeps importing
 * `InputDirective` from here; the selector is unchanged.
 */
export { HlmInput as InputDirective } from '@spartan-ng/helm/input';

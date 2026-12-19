import { describe, expect, it } from 'vitest';

import { canonicalPath } from './meta.service';

describe('canonicalPath', () => {
  it('keeps the root and plain paths', () => {
    expect(canonicalPath('/')).toBe('/');
    expect(canonicalPath('/police/offices/34')).toBe('/police/offices/34');
  });

  it('drops trailing slashes and fragments', () => {
    expect(canonicalPath('/issues/')).toBe('/issues');
    expect(canonicalPath('/welcome/#how')).toBe('/welcome');
  });

  it('keeps only content-selecting params, in a stable order', () => {
    expect(canonicalPath('/police/stations?districtId=10&context=Tirupathur')).toBe('/police/stations?districtId=10');
    expect(canonicalPath('/issues/?context=Namakkal&districtId=17&category=encroachment')).toBe(
      '/issues?districtId=17&category=encroachment',
    );
    expect(canonicalPath('/districts/kanniyakumari?lang=ta&utm_source=x')).toBe('/districts/kanniyakumari?lang=ta');
  });

  it('treats English as the default language', () => {
    expect(canonicalPath('/districts/kanniyakumari?lang=en')).toBe('/districts/kanniyakumari');
    expect(canonicalPath('/police/stations?lang=en&districtId=10')).toBe('/police/stations?districtId=10');
  });

  it('orders lang the same however it was appended (reciprocal hreflang)', () => {
    expect(canonicalPath('/police/stations?districtId=10&lang=ta')).toBe(canonicalPath('/police/stations?lang=ta&districtId=10'));
  });

  it('strips noise-only queries entirely', () => {
    expect(canonicalPath('/login?returnUrl=/issues/55')).toBe('/login');
    expect(canonicalPath('/government/police?name=Tiruppur')).toBe('/government/police');
  });
});

import { describe, expect, it } from 'vitest';
import { insertMention, removeMention, xWeightedLength } from './x-text';

describe('xWeightedLength', () => {
  it('counts weighted length the way X does', () => {
    expect(xWeightedLength('abc')).toBe(3);
    expect(xWeightedLength('தமிழ்')).toBe(5); // Tamil is below U+10FF: weight 1
    expect(xWeightedLength('🚧')).toBe(2);
  });
});

describe('insertMention', () => {
  it('adds a handle after the last existing tag, or at the end', () => {
    expect(insertMention('Fix it @a @b #NammaTN', 'c', ['a', 'b'])).toBe('Fix it @a @b @c #NammaTN');
    expect(insertMention('Fix it', 'c', [])).toBe('Fix it @c');
  });
});

describe('removeMention', () => {
  it('removes only the whole handle', () => {
    expect(removeMention('Fix it @ab @a #NammaTN', 'a')).toBe('Fix it @ab #NammaTN');
  });
});

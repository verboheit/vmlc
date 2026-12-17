import content from './content/volunteers.json';

// Only enter approved public details. These switches control display, not privacy.
type Entry = { name: string; published: boolean };
type Profile = Entry & { role?: string; photo?: string; linkedIn?: string };
type Quote = Entry & { quote: string };

function isPublished(entry: Entry) {
  return entry.published === true && entry.name.trim() !== '';
}

// VITE_SHOW_VOLUNTEERS also controls the profile gallery. Quotes are independent.
export const volunteerProfiles: Profile[] = content.profiles.filter(isPublished);
export const volunteerQuotes: Quote[] = content.quotes.filter(
  entry => isPublished(entry) && entry.quote.trim() !== '',
);

const TZ = "Asia/Jakarta";
const dateFmt = new Intl.DateTimeFormat("id-ID", { dateStyle: "medium", timeZone: TZ });
const dateTimeFmt = new Intl.DateTimeFormat("id-ID", {
  dateStyle: "medium",
  timeStyle: "short",
  timeZone: TZ,
});

export const formatDate = (iso: string): string => dateFmt.format(new Date(iso));
export const formatDateTime = (iso: string): string => dateTimeFmt.format(new Date(iso));
export const gradeLabel = (grade: number | null): string => (grade ? `Kelas ${grade}` : "-");

import { useState, useRef, useEffect } from "react";
import { useForm } from "react-hook-form";
import { zodResolver } from "@hookform/resolvers/zod";
import {
    Camera,
    MapPin,
    User,
    FileText,
    Send,
    CheckCircle,
    Plus,
    Loader2,
    Info,
} from "lucide-react";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Textarea } from "@/components/ui/textarea";
import {
    Card,
    CardContent,
    CardHeader,
    CardTitle,
    CardDescription,
} from "@/components/ui/card";
import {
    Form,
    FormControl,
    FormField,
    FormItem,
    FormLabel,
    FormMessage,
    FormDescription,
} from "@/components/ui/form";
import { useToast } from "@/hooks/use-toast";
import { cn } from "@/lib/utils";
import {
    submissionSchema,
    type SubmissionFormData,
} from "@/lib/validate/cms/user/submission.schema";

import { LocationPickerMap } from "@/components/UserDashboard/LocationPickerMap";
import { useAuth } from "@/contexts/AuthContext";
import { createSubmission } from "@/Api/service/submissions.service";

function fileToDataUrl(file: File): Promise<string> {
  return new Promise((resolve, reject) => {
    const reader = new FileReader();
    reader.onload = () => resolve(String(reader.result));
    reader.onerror = reject;
    reader.readAsDataURL(file);
  });
}



type UploadedImage = {
    file: File;
    preview: string;
};

export function SubmissionForm() {
    const { toast } = useToast();
    const { user, getToken } = useAuth();

    const [images, setImages] = useState<UploadedImage[]>([]);
    const [isSubmitting, setIsSubmitting] = useState(false);
    const [isSuccess, setIsSuccess] = useState(false);

    const fileInputRef = useRef<HTMLInputElement>(null);

    const form = useForm<SubmissionFormData>({
        resolver: zodResolver(submissionSchema),
        defaultValues: {
            name: "",
            email: "",
            phone: "",
            locationName: "",
            description: "",
            date: new Date().toISOString().split("T")[0],
            time: "",
        },
    });

    useEffect(() => {
        if (!user) return;
        const current = form.getValues();
        form.reset({
            ...current,
            name: user.name?.trim() || current.name,
            email: user.email || current.email,
        });
        // eslint-disable-next-line react-hooks/exhaustive-deps -- sync profile when session user loads
    }, [user?.id, user?.email, user?.name]);

    const handleImageUpload = (event: React.ChangeEvent<HTMLInputElement>) => {
        const files = Array.from(event.target.files || []);
        if (!files.length) return;

        const remainingSlots = 5 - images.length;

        const uploadedImages = files.slice(0, remainingSlots).map((file) => ({
            file,
            preview: URL.createObjectURL(file),
        }));

        setImages((prev) => [...prev, ...uploadedImages]);
        event.target.value = "";
    };

    const removeImage = (index: number) => {
        const image = images[index];
        if (image?.preview) {
            URL.revokeObjectURL(image.preview);
        }
        setImages((prev) => prev.filter((_, i) => i !== index));
    };

    const onSubmit = async (values: SubmissionFormData) => {
        if (images.length < 2) {
            toast({
                title: "Brak zdjęć",
                description:
                    "Potrzebujemy przynajmniej 2 zdjęć, aby zweryfikować newsa.",
                variant: "destructive",
            });
            return;
        }

        try {
            setIsSubmitting(true);

            const token = await getToken();
            if (!token) throw new Error("Brak sesji");

            const imageUrls = await Promise.all(
              images.map((image) => fileToDataUrl(image.file))
            );

            await createSubmission(token, values, imageUrls);

            setIsSuccess(true);
        } catch {
            toast({
                title: "Błąd",
                description: "Nie udało się wysłać zgłoszenia.",
                variant: "destructive",
            });
        } finally {
            setIsSubmitting(false);
        }
    };

    if (isSuccess) {
        return (
            <Card className="max-w-2xl mx-auto text-center p-8 md:p-16 subtle-shadow border-none rounded-[3rem] bg-white animate-in zoom-in duration-500">
                <div className="flex justify-center mb-8">
                    <div className="bg-emerald-100 p-6 rounded-[2rem] animate-bounce text-emerald-500">
                        <CheckCircle className="h-16 w-16" />
                    </div>
                </div>
                <CardTitle className="text-3xl md:text-5xl font-headline font-black mb-4">
                    Wielka robota!
                </CardTitle>
                <CardDescription className="text-lg md:text-xl font-medium text-slate-500 mb-10 leading-relaxed">
                    Twoje zgłoszenie jest już w drodze do naszych redaktorów.
                    <br className="hidden md:block" />
                    Damy Ci znać, gdy tylko zostanie opublikowane.
                </CardDescription>
                <Button
                    onClick={() => {
                        window.location.href = "/user/";
                    }}
                    size="lg"
                    className="rounded-2xl h-16 px-10 font-bold text-lg shadow-xl shadow-primary/20"
                >
                    Wróć do kokpitu
                </Button>
            </Card>
        );
    }

    return (
        <Card className="max-w-4xl mx-auto subtle-shadow border-none rounded-[2.5rem] bg-white overflow-hidden animate-in fade-in duration-700">
            <CardHeader className="bg-slate-50 p-6 md:p-12 border-b border-slate-100">
                <div className="flex flex-col md:flex-row md:items-center justify-between gap-6">
                    <div className="space-y-2">
                        <CardTitle className="text-3xl md:text-4xl font-headline font-black text-slate-900 leading-tight">
                            Powiedz nam, <br />
                            co się dzieje.
                        </CardTitle>
                        <CardDescription className="text-base md:text-lg font-medium text-slate-500">
                            Twój raport może zmienić bieg dnia innych mieszkańców.
                        </CardDescription>
                    </div>
                    <div className="bg-white p-4 rounded-3xl border border-slate-200 hidden md:flex items-center gap-3">
                        <div className="h-10 w-10 rounded-2xl bg-primary/10 flex items-center justify-center text-primary">
                            <Info className="h-5 w-5" />
                        </div>
                        <p className="text-xs font-bold text-slate-500 max-w-[120px]">
                            Weryfikacja trwa zazwyczaj 15 minut.
                        </p>
                    </div>
                </div>
            </CardHeader>

            <CardContent className="p-6 md:p-12">
                <Form {...form}>
                    <form
                        onSubmit={form.handleSubmit(onSubmit)}
                        className="space-y-10"
                    >
                        <div className="grid grid-cols-1 md:grid-cols-2 gap-10 md:gap-16">
                            <div className="space-y-8">
                                <div className="flex items-center gap-3 mb-2">
                                    <div className="h-8 w-8 rounded-xl bg-primary/10 flex items-center justify-center text-primary">
                                        <User className="h-4 w-4" />
                                    </div>
                                    <h3 className="font-headline font-black text-sm tracking-tight uppercase text-slate-400">
                                        Twój Profil
                                    </h3>
                                </div>

                                <div className="space-y-5">
                                    <FormField
                                        control={form.control}
                                        name="name"
                                        render={({ field }) => (
                                            <FormItem>
                                                <FormLabel className="text-[10px] font-black uppercase text-slate-500 tracking-widest">
                                                    Twoje Nazwisko
                                                </FormLabel>
                                                <FormControl>
                                                    <Input
                                                        placeholder="Jan Kowalski"
                                                        {...field}
                                                        className="h-12 md:h-14 rounded-2xl bg-slate-50 border-slate-200 focus:bg-white transition-all text-base font-bold"
                                                    />
                                                </FormControl>
                                                <FormMessage />
                                            </FormItem>
                                        )}
                                    />
                                    <div className="grid grid-cols-1 gap-5">
                                        <FormField
                                            control={form.control}
                                            name="email"
                                            render={({ field }) => (
                                                <FormItem>
                                                    <FormLabel className="text-[10px] font-black uppercase text-slate-500 tracking-widest">
                                                        Kontakt E-mail
                                                    </FormLabel>
                                                    <FormControl>
                                                        <Input
                                                            placeholder="jan@redakcja.pl"
                                                            type="email"
                                                            {...field}
                                                            className="h-12 md:h-14 rounded-2xl bg-slate-50 border-slate-200 focus:bg-white transition-all font-bold"
                                                        />
                                                    </FormControl>
                                                    <FormMessage />
                                                </FormItem>
                                            )}
                                        />
                                        <FormField
                                            control={form.control}
                                            name="phone"
                                            render={({ field }) => (
                                                <FormItem>
                                                    <FormLabel className="text-[10px] font-black uppercase text-slate-500 tracking-widest">
                                                        Numer Telefonu
                                                    </FormLabel>
                                                    <FormControl>
                                                        <Input
                                                            placeholder="+48 000 000 000"
                                                            {...field}
                                                            className="h-12 md:h-14 rounded-2xl bg-slate-50 border-slate-200 focus:bg-white transition-all font-bold"
                                                        />
                                                    </FormControl>
                                                    <FormMessage />
                                                </FormItem>
                                            )}
                                        />
                                    </div>
                                </div>
                            </div>

                            <div className="space-y-8">
                                <div className="flex items-center gap-3 mb-2">
                                    <div className="h-8 w-8 rounded-xl bg-primary/10 flex items-center justify-center text-primary">
                                        <MapPin className="h-4 w-4" />
                                    </div>
                                    <h3 className="font-headline font-black text-sm tracking-tight uppercase text-slate-400">
                                        Gdzie i kiedy
                                    </h3>
                                </div>

                                <div className="space-y-5">
                                    <FormField
                                        control={form.control}
                                        name="locationName"
                                        render={({ field }) => (
                                            <FormItem>
                                                <FormLabel className="text-[10px] font-black uppercase text-slate-500 tracking-widest">
                                                    Miejsce (Opisz słownie)
                                                </FormLabel>
                                                <FormControl>
                                                    <Input
                                                        placeholder="np. Skrzyżowanie Głogowskiej i Roosevelta"
                                                        {...field}
                                                        className="h-12 md:h-14 rounded-2xl bg-slate-50 border-slate-200 focus:bg-white font-bold"
                                                    />
                                                </FormControl>
                                                <FormMessage />
                                            </FormItem>
                                        )}
                                    />

                                    <FormField
                                        control={form.control}
                                        name="lat"
                                        render={() => {
                                            const lat = form.watch("lat");
                                            const lng = form.watch("lng");
                                            const pin =
                                                typeof lat === "number" &&
                                                typeof lng === "number"
                                                    ? { lat, lng }
                                                    : null;
                                            return (
                                                <FormItem>
                                                    <FormControl>
                                                        <LocationPickerMap
                                                            value={pin}
                                                            onChange={(coords, addressLabel) => {
                                                                form.setValue("lat", coords.lat, {
                                                                    shouldValidate: true,
                                                                });
                                                                form.setValue("lng", coords.lng, {
                                                                    shouldValidate: true,
                                                                });
                                                                if (
                                                                    addressLabel &&
                                                                    !form.getValues("locationName")
                                                                ) {
                                                                    form.setValue(
                                                                        "locationName",
                                                                        addressLabel
                                                                    );
                                                                }
                                                            }}
                                                        />
                                                    </FormControl>
                                                    {(form.formState.errors.lat ||
                                                        form.formState.errors.lng) && (
                                                        <p className="text-[10px] font-bold text-destructive">
                                                            {form.formState.errors.lat?.message ??
                                                                form.formState.errors.lng?.message}
                                                        </p>
                                                    )}
                                                </FormItem>
                                            );
                                        }}
                                    />

                                    <div className="grid grid-cols-2 gap-4">
                                        <FormField
                                            control={form.control}
                                            name="date"
                                            render={({ field }) => (
                                                <FormItem>
                                                    <FormLabel className="text-[10px] font-black uppercase text-slate-500 tracking-widest">
                                                        Data
                                                    </FormLabel>
                                                    <FormControl>
                                                        <Input
                                                            type="date"
                                                            {...field}
                                                            className="h-12 md:h-14 rounded-2xl bg-slate-50 border-slate-200 font-bold"
                                                        />
                                                    </FormControl>
                                                </FormItem>
                                            )}
                                        />
                                        <FormField
                                            control={form.control}
                                            name="time"
                                            render={({ field }) => (
                                                <FormItem>
                                                    <FormLabel className="text-[10px] font-black uppercase text-slate-500 tracking-widest">
                                                        Godzina
                                                    </FormLabel>
                                                    <FormControl>
                                                        <Input
                                                            type="time"
                                                            {...field}
                                                            className="h-12 md:h-14 rounded-2xl bg-slate-50 border-slate-200 font-bold"
                                                        />
                                                    </FormControl>
                                                </FormItem>
                                            )}
                                        />
                                    </div>
                                </div>
                            </div>
                        </div>

                        <div className="space-y-8">
                            <div className="flex items-center gap-3 mb-2">
                                <div className="h-8 w-8 rounded-xl bg-primary/10 flex items-center justify-center text-primary">
                                    <FileText className="h-4 w-4" />
                                </div>
                                <h3 className="font-headline font-black text-sm tracking-tight uppercase text-slate-400">
                                    Opis zdarzenia
                                </h3>
                            </div>

                            <FormField
                                control={form.control}
                                name="description"
                                render={({ field }) => (
                                    <FormItem>
                                        <FormControl>
                                            <Textarea
                                                placeholder="Opisz sytuację ze szczegółami... Co się stało? Czy są utrudnienia?"
                                                className="min-h-[140px] md:min-h-[180px] rounded-[2rem] bg-slate-50 border-slate-200 focus:bg-white p-6 text-base font-medium resize-none transition-all"
                                                {...field}
                                            />
                                        </FormControl>
                                        <FormDescription className="text-[10px] font-black text-slate-400 uppercase tracking-tighter mt-2 text-right">
                                            Minimum 10 znaków.
                                        </FormDescription>
                                        <FormMessage />
                                    </FormItem>
                                )}
                            />
                        </div>

                        <div className="space-y-8">
                            <div className="flex items-center gap-3 mb-2">
                                <div className="h-8 w-8 rounded-xl bg-primary/10 flex items-center justify-center text-primary">
                                    <FileText className="h-4 w-4" />
                                </div>
                                <h3 className="font-headline font-black text-sm tracking-tight uppercase text-slate-400">
                                    Opis zdarzenia
                                </h3>
                            </div>

                            <FormField
                                control={form.control}
                                name="description"
                                render={({ field }) => (
                                    <FormItem>
                                        <FormControl>
                                            <Textarea
                                                placeholder="Opisz sytuację ze szczegółami... Co się stało? Czy są utrudnienia?"
                                                className="min-h-[140px] md:min-h-[180px] rounded-[2rem] bg-slate-50 border-slate-200 focus:bg-white p-6 text-base font-medium resize-none transition-all"
                                                {...field}
                                            />
                                        </FormControl>
                                        <FormDescription className="text-[10px] font-black text-slate-400 uppercase tracking-tighter mt-2 text-right">
                                            Minimum 10 znaków.
                                        </FormDescription>
                                        <FormMessage />
                                    </FormItem>
                                )}
                            />
                        </div>

                        <div className="space-y-8">
                            <div className="flex items-center gap-3 mb-2">
                                <div className="h-8 w-8 rounded-xl bg-primary/10 flex items-center justify-center text-primary">
                                    <Camera className="h-4 w-4" />
                                </div>
                                <h3 className="font-headline font-black text-sm tracking-tight uppercase text-slate-400">
                                    Dowody zdjęciowe
                                </h3>
                            </div>

                            <input
                                ref={fileInputRef}
                                type="file"
                                accept="image/*"
                                capture="environment"
                                multiple
                                className="hidden"
                                onChange={handleImageUpload}
                            />

                            <div className="grid grid-cols-2 sm:grid-cols-3 md:grid-cols-5 gap-4">
                                {images.map((img, i) => (
                                    <div
                                        key={i}
                                        className="relative aspect-square rounded-3xl overflow-hidden border-4 border-white shadow-lg animate-in fade-in zoom-in"
                                    >
                                        <img
                                            src={img.preview}
                                            alt={`Upload ${i}`}
                                            className="absolute inset-0 h-full w-full object-cover"
                                        />
                                        <button
                                            type="button"
                                            onClick={() => removeImage(i)}
                                            className="absolute top-2 right-2 h-6 w-6 bg-rose-500 text-white rounded-full flex items-center justify-center shadow-md hover:scale-110 transition-transform"
                                        >
                                            ×
                                        </button>
                                    </div>
                                ))}
                                {images.length < 5 && (
                                    <button
                                        type="button"
                                        onClick={() => fileInputRef.current?.click()}
                                        className="aspect-square rounded-[2rem] border-2 border-dashed border-slate-200 bg-slate-50 flex flex-col items-center justify-center gap-3 hover:bg-slate-100 hover:border-primary hover:text-primary transition-all group"
                                    >
                                        <div className="h-10 w-10 rounded-2xl bg-white flex items-center justify-center shadow-sm group-hover:scale-110 transition-transform">
                                            <Plus className="h-6 w-6 text-slate-400 group-hover:text-primary" />
                                        </div>
                                        <span className="text-[10px] font-black uppercase tracking-[0.2em] text-slate-400 group-hover:text-primary">
                                            Dodaj
                                        </span>
                                    </button>
                                )}
                            </div>
                            <div className="flex items-center gap-4 bg-slate-50 p-4 rounded-2xl">
                                <div className="h-2 flex-1 rounded-full bg-slate-200 overflow-hidden">
                                    <div
                                        className={cn(
                                            "h-full transition-all duration-500",
                                            images.length < 2
                                                ? "bg-rose-500"
                                                : "bg-emerald-500"
                                        )}
                                        style={{
                                            width: `${Math.min((images.length / 2) * 100, 100)}%`,
                                        }}
                                    />
                                </div>
                                <span
                                    className={cn(
                                        "text-[10px] font-black uppercase tracking-widest whitespace-nowrap",
                                        images.length >= 2
                                            ? "text-emerald-500"
                                            : "text-slate-400"
                                    )}
                                >
                                    {images.length}/2 Wymagane
                                </span>
                            </div>
                        </div>

                        <Button
                            type="submit"
                            size="lg"
                            disabled={isSubmitting}
                            className="w-full h-16 md:h-20 rounded-[2rem] text-lg md:text-xl font-black gap-4 shadow-2xl shadow-primary/20 transition-all hover:scale-[1.01] active:scale-[0.98]"
                        >
                            {isSubmitting ? (
                                <>
                                    Przesyłamy...{" "}
                                    <Loader2 className="h-6 w-6 animate-spin" />
                                </>
                            ) : (
                                <>
                                    Wyślij Raport <Send className="h-6 w-6" />
                                </>
                            )}
                        </Button>
                    </form>
                </Form>
            </CardContent>
        </Card>
    );
}

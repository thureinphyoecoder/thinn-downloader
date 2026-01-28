import React from "react";
import {
  AlertDialog,
  AlertDialogAction,
  AlertDialogCancel,
  AlertDialogContent,
  AlertDialogDescription,
  AlertDialogFooter,
  AlertDialogHeader,
  AlertDialogTitle,
} from "../ui/alert-dialog";
import { motion } from "framer-motion";
import { Trash2, X, AlertTriangle } from "lucide-react";

interface DeleteConfirmModalProps {
  isOpen: boolean;
  onClose: () => void;
  onConfirm: () => void;
}

export const DeleteConfirmModal = ({ isOpen, onClose, onConfirm }: DeleteConfirmModalProps) => {
  return (
    <AlertDialog open={isOpen} onOpenChange={onClose}>
      <AlertDialogContent className="bg-gradient-to-b from-[#0b0d11] to-[#0d0f14] border border-white/[0.08] text-slate-200 rounded-3xl max-w-md p-0 overflow-hidden shadow-2xl shadow-black/60 backdrop-blur-xl">
        {/* Header with close button */}
        <div className="relative px-8 pt-8 pb-6 border-b border-white/[0.06]">
          <button
            onClick={onClose}
            className="absolute right-6 top-6 p-2 rounded-full hover:bg-white/10 text-slate-400 hover:text-white transition-all duration-200 z-10"
          >
            <X size={20} strokeWidth={2.5} />
          </button>

          <div className="flex items-center justify-center mb-4">
            <div className="w-16 h-16 rounded-2xl bg-red-500/15 border border-red-500/30 flex items-center justify-center shadow-inner shadow-red-500/10">
              <Trash2 className="text-red-400" size={28} strokeWidth={2} />
            </div>
          </div>

          <AlertDialogHeader className="space-y-3 text-center">
            <AlertDialogTitle className="text-2xl font-black text-white tracking-tight">
              Delete This Download?
            </AlertDialogTitle>
            <AlertDialogDescription className="text-slate-400 text-[13px] leading-relaxed">
              This action will remove the task from the list and
              <span className="text-red-400 font-semibold block mt-2">
                permanently delete the file from your computer.
              </span>
            </AlertDialogDescription>
          </AlertDialogHeader>
        </div>

        {/* Warning section */}
        <div className="px-8 py-5 bg-black/20 border-t border-white/[0.04] flex items-center gap-3">
          <AlertTriangle size={18} className="text-amber-400 flex-shrink-0" strokeWidth={2.5} />
          <p className="text-[12px] text-slate-400 leading-tight">
            This action cannot be undone. The file will be lost forever.
          </p>
        </div>

        {/* Footer buttons */}
        <AlertDialogFooter className="px-8 py-6 flex flex-col sm:flex-row gap-4 border-t border-white/[0.04]">
          <AlertDialogCancel
            onClick={onClose}
            className="flex-1 h-12 rounded-2xl bg-white/[0.06] border border-white/[0.08] text-slate-300 hover:bg-white/[0.12] hover:text-white transition-all duration-300 font-medium text-sm uppercase tracking-wider"
          >
            Cancel
          </AlertDialogCancel>

          <AlertDialogAction
            onClick={(e) => {
              e.preventDefault();
              onConfirm();
            }}
            className="flex-1 h-12 rounded-2xl bg-gradient-to-r from-red-600 to-red-500 hover:from-red-500 hover:to-red-400 text-white font-black text-sm uppercase tracking-wider shadow-lg shadow-red-600/30 transition-all duration-300 border-none"
          >
            Confirm & Delete
          </AlertDialogAction>
        </AlertDialogFooter>

        {/* Subtle gradient overlay */}
        <div className="absolute inset-0 bg-gradient-to-b from-transparent via-transparent to-black/30 pointer-events-none" />
      </AlertDialogContent>
    </AlertDialog>
  );
};
